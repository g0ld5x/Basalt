package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type ValueType uint8

const (
	Int ValueType = iota
	Float
	String
	Char
)

type Value struct {
	Type ValueType

	IntVal   int64
	FloatVal float64
	StrVal   string
	CharVal  rune
}

type Variable struct {
	Value Value
	Const bool
}
type Token struct {
	kind byte    // 'n', '+', '-', '*', '/'
	val  float64 // only used if kind == 'n'
}

func tokenize(expr string) []Token {
	tokens := make([]Token, 0, len(expr)/2)

	var num float64
	var hasNum bool

	for i := 0; i < len(expr); i++ {
		c := expr[i]

		if c == ' ' {
			continue
		}

		// number
		if c >= '0' && c <= '9' {
			hasNum = true
			num = num*10 + float64(c-'0')
			continue
		}

		if hasNum {
			tokens = append(tokens, Token{'n', num})
			num = 0
			hasNum = false
		}

		// operator
		tokens = append(tokens, Token{kind: c})
	}

	if hasNum {
		tokens = append(tokens, Token{'n', num})
	}

	return tokens
}
func evaluate(expression string) float64 {
	tokens := tokenize(expression)

	// PASS 1: * and /
	write := 0
	for read := 0; read < len(tokens); read++ {
		t := tokens[read]

		if t.kind == '*' || t.kind == '/' {
			left := tokens[write-1].val
			right := tokens[read+1].val

			if t.kind == '*' {
				tokens[write-1].val = left * right
			} else {
				tokens[write-1].val = left / right
			}

			// skip right operand
			read++
			continue
		}

		tokens[write] = t
		write++
	}
	tokens = tokens[:write]

	// PASS 2: + and -
	write = 0
	for read := 0; read < len(tokens); read++ {
		t := tokens[read]

		if t.kind == '+' || t.kind == '-' {
			left := tokens[write-1].val
			right := tokens[read+1].val

			if t.kind == '+' {
				tokens[write-1].val = left + right
			} else {
				tokens[write-1].val = left - right
			}

			read++
			continue
		}

		tokens[write] = t
		write++
	}
	tokens = tokens[:write]

	return tokens[0].val
}

const bufSize = 64 * 1024

type FastWriter struct {
	buf []byte
	ptr int
}

func NewFastWriter() *FastWriter {
	return &FastWriter{
		buf: make([]byte, bufSize),
		ptr: 0,
	}
}

func (fw *FastWriter) WriteString(s string) {
	strLen := len(s)

	if fw.ptr+strLen > bufSize {
		fw.Flush()
		if strLen > bufSize {
			_, _ = syscall.Write(1, []byte(s))
			return
		}
	}

	copy(fw.buf[fw.ptr:], s)
	fw.ptr += strLen
}

func (fw *FastWriter) Flush() {
	if fw.ptr > 0 {
		_, _ = syscall.Write(1, fw.buf[:fw.ptr])
		fw.ptr = 0
	}
}
func main() {

	writer := NewFastWriter()
	var openers = [4]rune{'(', '{', '[', '\x22'}
	//var closers = [4]rune{')', '}', ']', '\x22'}
	in := bufio.NewReader(os.Stdin)
	for {

		line, _ := in.ReadString('\n')
		line = strings.TrimSpace(line)
		command, arg, _ := strings.Cut(line, string(openers[0]))
		if command == "write" {
			start := time.Now()

			var sb strings.Builder
			sb.Grow(len(arg)) // preallocate once

			writeMode := false

			for i := 0; i < len(arg); i++ {
				c := arg[i]

				if c == byte(openers[3]) {
					writeMode = !writeMode
					continue
				}

				if writeMode {
					sb.WriteByte(c)
				}
			}

			writer.WriteString(sb.String())

			// avoid flushing every time (huge win)
			// writer.Flush()

			fmt.Println("Runtime:", time.Since(start))
		}
		if command == "eval" {
			start := time.Now()
			fmt.Println(evaluate(arg))
			elapsed := time.Since(start)
			fmt.Println("Runtime:", elapsed)
		}

		//let(var,int,x,3)  there is 5 main types of data: int,float,string,char,auto(chooses the type automatically based on the value).
		//  to declare strings use "" to declare chars use ''.
		//  use the var argument for variables, use the const argument for constants
		if command == "let" {
			arg = strings.Trim(arg, ")")
			skip := true
			args := strings.Split(arg, ",")

			if len(args) != 4 {
				s := strconv.Itoa(len(args))
				writer.WriteString("The command let takes 4 arguments, " + s + " provided!")
				writer.Flush()
				skip = false
			}
			if args[0] != "var" && args[0] != "const" || !skip {
				writer.WriteString("var or const expected, not given.")
				writer.Flush()
				skip = true
			}
			if args[1] != "int" && args[1] != "float" && args[1] != "string" && args[1] != "char" && args[1] != "auto" || !skip {
				writer.WriteString("Unknown data type.")
				writer.Flush()
				skip = true
			}
			
		}
		//writeln("hello world",bytesize)
		if command == "writeln" {
			start := time.Now()

			var sb strings.Builder
			sb.Grow(len(arg)) // preallocate once

			writeMode := false

			for i := 0; i < len(arg); i++ {
				c := arg[i]

				if c == byte(openers[3]) {
					writeMode = !writeMode
					continue
				}

				if writeMode {
					sb.WriteByte(c)
				}
			}

			writer.WriteString(sb.String())
			writer.WriteString("/n")

			// avoid flushing every time (huge win)
			// writer.Flush()

			fmt.Println("Runtime:", time.Since(start))
		}
		//test command for multi-arg commands (basically boilerplate for multi-arg commands)
		//multiply(2,4) => 8
		if command == "multiply" {

			arg = strings.Trim(arg, ")")

			args := strings.Split(arg, ",")

			result := 1

			for _, a := range args {
				n, err := strconv.Atoi(strings.TrimSpace(a))
				if err != nil {
					fmt.Println("invalid number:", a)
					return
				}
				result *= n
			}

			fmt.Println(result)
			for j := 0; j < len(args); j++ {
				fmt.Println(args[j])
			}
		}
	}
}
