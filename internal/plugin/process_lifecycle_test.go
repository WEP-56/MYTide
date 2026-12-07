package plugin

import (
	"os"
	"testing"
	"time"
)

// Revocation must reap a process even when its output queue is full and nobody calls readLine.
func TestRevocationReapsBlockedOutput(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(echoEnv, "flood")
	p := load(t, `{"id":"flood","permissions":{"process":true}}`, `export function suggest(){ host.spawn(host.setting("program"),[]); return []; }`)
	if err := p.SetSetting("program", self); err != nil {
		t.Fatal(err)
	}
	if err := p.Grant(true); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Suggest(""); err != nil {
		t.Fatal(err)
	}
	p.vm.mu.Lock()
	var child *program
	for pr := range p.vm.programs {
		child = pr
	}
	p.vm.mu.Unlock()
	if child == nil {
		t.Fatal("missing process")
	}
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for len(child.lines) < cap(child.lines) {
		select {
		case <-deadline.C:
			t.Fatal("helper did not fill output queue")
		case <-tick.C:
		}
	}
	if err := p.Grant(false); err != nil {
		t.Fatal(err)
	}
	select {
	case <-child.done:
	case <-time.After(5 * time.Second):
		t.Fatal("revoked process was not reaped")
	}
	if child.waitErr == nil {
		t.Fatal("flooding process should have been killed")
	}
}
