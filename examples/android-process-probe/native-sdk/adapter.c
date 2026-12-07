#include <dlfcn.h>
#include <stdio.h>
#include <string.h>

__attribute__((visibility("default"))) int mytide_probe_adapter_callback(int value) { return value * 2; }
int main(int argc, char **argv) {
    const char *name = argc > 1 && strcmp(argv[1], "missing") == 0 ? "libprobe_missing.so" : "libprobe_sdk.so";
    void *sdk = dlopen(name, RTLD_NOW | RTLD_LOCAL);
    if (!sdk) { fprintf(stderr,"sdk-load-failed: %s\n",dlerror()); return 71; }
    int (*request)(int) = (int (*)(int))dlsym(sdk, "probe_sdk_request");
    if (!request) { fputs("sdk-symbol-missing\n", stderr); return 72; }
    printf("sdk-result:%d\n", request(19));
    return 0;
}
