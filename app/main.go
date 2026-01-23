package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

var (
	builtin = []string{"echo", "exit", "type"}
)

func main() {
	for {
		fmt.Printf("$ ")
		cmd, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}
		cmd = cmd[:len(cmd)-1] // 除去换行符
		if cmd == "exit" {
			return
		}

		tmp := strings.Split(cmd, " ")

		switch tmp[0] {
		case "echo":
			fmt.Println(cmd[5:])
		case "type":
			if slices.Contains(builtin, tmp[1]) {
				fmt.Printf("%s is a shell builtin\n", tmp[1])
			} else {
				fmt.Printf("%s: not found\n", tmp[1])
			}
		default:
			fmt.Printf("%s: command not found\n", tmp[0])
		}

	}
}
