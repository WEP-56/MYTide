#include <cstdio>
int main(int argc, char **argv) {
    char line[128];
    while (std::fgets(line, sizeof(line), stdin)) { std::printf("cpp:%s", line); std::fflush(stdout); }
    return 0;
}
