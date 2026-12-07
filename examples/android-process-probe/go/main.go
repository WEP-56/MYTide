package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		if scanner.Text() == "sdk-child" {
			if err := sdkChildCheck(); err != nil {
				fmt.Println("sdk-child-failed")
			} else {
				fmt.Println("sdk-child-ok")
			}
			continue
		}
		if scanner.Text() == "environment" {
			if err := environmentCheck(); err != nil {
				fmt.Println("environment-failed:" + err.Error())
			} else {
				fmt.Println("environment-ok")
			}
			continue
		}
		fmt.Println("go:" + scanner.Text())
	}
}
