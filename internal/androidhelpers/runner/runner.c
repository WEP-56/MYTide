#include <dlfcn.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/prctl.h>
#include <signal.h>
#include <unistd.h>

// The only business-independent executable shipped by the host. Each invocation
// loads one versioned plugin library in its own process and inherits stdio.
int main(int argc, char **argv) {
    if (argc < 3) { fputs("usage: runner library argv0 [args...]\n", stderr); return 64; }
    pid_t parent = getppid();
    if (prctl(PR_SET_PDEATHSIG, SIGKILL) != 0 || parent == 1 || getppid() != parent) return 70;
    // SDKs opened later by the adapter may import its exported callbacks (for
    // example a plugin-owned N-API shim). Match executable-style visibility.
    // This scope is confined to this one helper process, not the application.
    void *library = dlopen(argv[1], RTLD_NOW | RTLD_GLOBAL);
    if (!library) { fprintf(stderr, "helper load failed: %s\n", dlerror()); return 65; }
    int (*entry)(int, char **) = (int (*)(int, char **))dlsym(library, "mytide_helper_main_v1");
    if (!entry) { fprintf(stderr, "helper entry missing: %s\n", dlerror()); return 66; }
    // Keep the library resident until process exit: helper-created threads may
    // still refer to it. stdio is flushed by the ordinary C runtime exit path.
    return entry(argc - 2, argv + 2);
}
