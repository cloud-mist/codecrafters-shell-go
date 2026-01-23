package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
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
		if cmd[:4] == "echo" {
			fmt.Println(cmd[5:])
		} else {
			fmt.Printf("%s: command not found\n", cmd)
		}

	}
}
