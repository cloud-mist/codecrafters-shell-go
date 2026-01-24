package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/pkg/errors"
)

var (
	builtin = []string{"echo", "exit", "type", "pwd", "cd"}
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("$ ")

		if !scanner.Scan() {
			break
		}

		cmd := scanner.Text()

		tmp := parseArgs(cmd)
		if len(tmp) == 0 {
			continue
		}

		command := tmp[0]

		if command == "exit" {
			return
		}

		switch command {
		case "echo":
			if slices.ContainsFunc(tmp, func(s string) bool {
				return s == ">" || s == "1>" || s == "2>" || s == ">>" || s == "1>>" || s == "2>>"
			}) {
				execExternal(tmp)
				continue
			} else {
				fmt.Println(strings.Join(tmp[1:], " "))
			}
		case "type":
			if len(tmp) < 2 {
				continue
			}

			arg := tmp[1]

			if slices.Contains(builtin, arg) {
				// 如果是内建命令
				fmt.Printf("%s is a shell builtin\n", arg)
				continue
			} else if fullpath, err := exec.LookPath(arg); err == nil {
				// 如果不是，但能从PATH找到
				fmt.Printf("%s is %s\n", arg, fullpath)
			} else {
				// PATH也找不到
				fmt.Printf("%s: not found\n", arg)
			}
		case "pwd":
			dir, _ := os.Getwd()
			fmt.Println(dir)
		case "cd":
			path := ""
			if len(tmp) < 2 || tmp[1] == "~" {
				// 如果是cd 或者是cd ～，回到家目录
				path, _ = os.UserHomeDir()
			} else {
				path = tmp[1]

			}
			err := os.Chdir(path)
			if err != nil {
				fmt.Printf("cd: %s: No such file or directory\n", path)
			}
		default:
			execExternal(tmp)
		}
	}
}

// 执行外部命令
func execExternal(cmd []string) {
	// <<<
	var args []string
	var stdoutFile, stderrFile string

	flag1 := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	flag2 := os.O_WRONLY | os.O_CREATE | os.O_TRUNC

	for i := 1; i < len(cmd); i++ {
		switch cmd[i] {
		case ">", "1>":
			if i+1 < len(cmd) {
				stdoutFile = cmd[i+1]
				i++
			}
		case "2>":
			if i+1 < len(cmd) {
				stderrFile = cmd[i+1]
				i++
			}
		case ">>", "1>>":
			if i+1 < len(cmd) {
				stdoutFile = cmd[i+1]
				flag1 = os.O_WRONLY | os.O_CREATE | os.O_APPEND
				i++
			}
		case "2>>":
			if i+1 < len(cmd) {
				stderrFile = cmd[i+1]
				flag2 = os.O_WRONLY | os.O_CREATE | os.O_APPEND
				i++
			}
		default:
			args = append(args, cmd[i])
		}
	}

	c := exec.Command(cmd[0], args...)

	if stdoutFile != "" {
		file, _ := os.OpenFile(stdoutFile, flag1, 0644)
		defer file.Close()
		c.Stdout = file
	} else {
		c.Stdout = os.Stdout
	}

	if stderrFile != "" {
		file, _ := os.OpenFile(stderrFile, flag2, 0644)
		defer file.Close()
		c.Stderr = file
	} else {
		c.Stderr = os.Stderr
	}

	c.Stdin = os.Stdin

	if err := c.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			fmt.Printf("%s: command not found\n", cmd[0])
		}
	}
	// >>>
}

// 解析器
func parseArgs(input string) (res []string) {
	// <<<
	var cur strings.Builder
	singleQuote := false
	doubleQuote := false
	backslash := false

	for i := range len(input) {
		ch := input[i]

		if backslash { // 如果之前是\，那么这个字符就原样存
			cur.WriteByte(ch)
			backslash = false
			continue
		}

		if ch == '\\' {
			if singleQuote {
				cur.WriteByte(ch)
			} else if doubleQuote {
				if i+1 < len(input) {
					nextch := input[i+1]
					if nextch == '"' || nextch == '\\' || nextch == '$' || nextch == '`' { // 双引号内这几种情况转义
						backslash = true
						continue
					}
				}
				cur.WriteByte(ch)
			} else {
				backslash = true
			}
			continue
		}

		if ch == '\'' && !doubleQuote { // 切换引号状态状态
			singleQuote = !singleQuote
			continue
		}

		if ch == '"' && !singleQuote {
			doubleQuote = !doubleQuote
			continue
		}

		if ch == ' ' && !singleQuote && !doubleQuote {
			// 没有进入引号状态并且是一个空格时,把内容存储，并把cur置为空
			if cur.Len() > 0 {
				res = append(res, cur.String())
				cur.Reset()
			}
		} else {
			// 其他情况,原样存储
			cur.WriteByte(ch)
		}
	}

	if cur.Len() > 0 {
		res = append(res, cur.String())
	}

	return
	// >>>
}
