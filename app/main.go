package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

var (
	builtin = []string{"echo", "exit", "type"}
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("$ ")

		if !scanner.Scan() {
			break
		}

		cmd := scanner.Text()
		// 处理是空的情况
		if cmd == "" {
			continue
		}

		tmp := strings.Split(cmd, " ")
		command := tmp[0]

		if command == "exit" {
			return
		}

		switch command {
		case "echo":
			fmt.Println(strings.Join(tmp[1:], " "))
		case "type":
			if len(tmp) < 2 {
				continue
			}

			arg := tmp[1]

			//  如果是内建命令
			if slices.Contains(builtin, arg) {
				fmt.Printf("%s is a shell builtin\n", arg)
				continue
			}

			// 从PATH里找
			if fullpath, err := exec.LookPath(arg); err == nil {
				fmt.Printf("%s is %s\n", arg, fullpath)
			} else {
				fmt.Printf("%s: not found\n", arg)
			}

		default:
			fmt.Printf("%s: command not found\n", command)
		}
	}
}
