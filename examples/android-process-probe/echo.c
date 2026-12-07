// Test helper: build with scripts/build-android-helper.ps1 into the plugin's bin/echo.so.
#include <stdio.h>
#include <string.h>
#include <unistd.h>

int main(int argc, char **argv) {
    if (argc > 1 && strcmp(argv[1], "fail") == 0) {
        fputs("probe failure", stderr);
        return 7;
    }
    if (argc > 1 && strcmp(argv[1], "hold") == 0) {
        for (;;) pause();
    }
    char line[4096];
    while (fgets(line, sizeof(line), stdin)) {
        printf("echo:%s", line);
        fflush(stdout);
    }
    return 0;
}
