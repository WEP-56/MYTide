//go:build ignore

// Copied into an isolated test app's plugin package by test-android-protocol.ps1.
package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

func init() { go runAndroidProbe() }

func runAndroidProbe() {
	root := "/data/user/0/app.mytide.protocolprobe/files"
	report := map[string]any{}
	defer func() {
		b, _ := json.MarshalIndent(report, "", "  ")
		os.MkdirAll(root, 0700)
		os.WriteFile(filepath.Join(root, "protocol-probe.json"), b, 0600)
	}()
	ready := false
	for i := 0; i < 30; i++ {
		time.Sleep(time.Second)
		if dir, _, err := platformAndroidRuntime(); err == nil && dir != "" {
			ready = true
			break
		}
	}
	if !ready {
		report["error"] = "Android runtime did not initialize"
		return
	}
	os.Setenv("MYTIDE_PROBE_EMPTY", "")
	os.Setenv("MYTIDE_PROBE_COMPLEX", "a=b 空格")
	os.Unsetenv("MYTIDE_PROBE_ABSENT")
	os.Setenv("TMPDIR", root)
	dir := filepath.Join(root, "probe")
	os.MkdirAll(dir, 0700)
	os.MkdirAll(filepath.Join(dir, "bin"), 0700)
	for _, name := range []string{"echo", "goecho", "cppecho", "sdk", "libprobe_sdk", "libprobe_math"} {
		b, e := os.ReadFile(filepath.Join(root, name+".so"))
		if e != nil {
			report["error"] = e.Error()
			return
		}
		path := filepath.Join(dir, "bin", name+".so")
		os.Remove(path)
		if e = os.WriteFile(path, b, 0400); e != nil {
			report["error"] = e.Error()
			return
		}
	}
	os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(`{"id":"probe","permissions":{"process":["bin/echo","bin/goecho","bin/cppecho","bin/sdk"]},"android":{"version":1,"supported":true}}`), 0600)
	os.WriteFile(filepath.Join(dir, "index.js"), []byte(`
export async function suggest({query}) {
 if(query === "caps") return [JSON.stringify(host.capabilities())];
 if(query === "hold") return [String(host.spawn("bin/echo",["hold"]).pid)];
 const command=query === "go" || query === "environment" || query === "sdkChild" ? "bin/goecho" : query === "sdk" || query === "sdkMissing" ? "bin/sdk" : query === "cpp" ? "bin/cppecho" : "bin/echo";
 const child=host.spawn(command,query === "fail" ? ["fail"] : query === "sdkMissing" ? ["missing"] : []);
 if(query !== "fail" && query !== "sdk" && query !== "sdkMissing") child.write(query === "environment" ? "environment\n" : query === "sdkChild" ? "sdk-child\n" : "hello\n");
 child.closeStdin();const line=await child.readLine();const eof=await child.readLine();
 return [String(line),String(eof),String(await child.wait()),String(await child.wait()),child.errorOutput()];
}`), 0600)
	data := filepath.Join(dir, "data")
	p, err := Load(dir, data)
	if err != nil {
		report["error"] = err.Error()
		return
	}
	defer p.Close()
	if err = p.Grant(false); err != nil {
		report["error"] = err.Error()
		return
	}
	_, err = p.Suggest("echo")
	report["ungrantedDenied"] = err != nil
	if err = p.Grant(true); err != nil {
		report["error"] = err.Error()
		return
	}
	for _, q := range []string{"caps", "echo", "fail", "go", "cpp", "environment", "sdk", "sdkMissing", "sdkChild"} {
		v, e := p.Suggest(q)
		report[q] = v
		if e != nil {
			report[q+"Error"] = e.Error()
		}
	}
	v, err := p.Suggest("hold")
	if err != nil || len(v) != 1 {
		report["holdError"] = fmt.Sprint(err)
	} else {
		pid, _ := strconv.Atoi(v[0])
		p.Close()
		for i := 0; i < 50; i++ {
			if syscall.Kill(pid, 0) == syscall.ESRCH {
				report["closeKilledProcess"] = true
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	p.Grant(false)
	_, err = p.Suggest("echo")
	report["revokedDenied"] = err != nil
}
