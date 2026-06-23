package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

type CLI struct {
	dbg   bool
	idict []string
}

func (cli *CLI) Parse_args() {
	args := os.Args
	for _, v := range args {
		v = strings.ToLower(v)
		if strings.HasPrefix(v, "--idir=") {
			cli.idict = append(cli.idict, v[8:])
		} else if v == "-d" || v == "--debug" {
			cli.dbg = true
		} else {
			cli.idict = append(cli.idict, v)
		}
	}
}

// Map transforms a slice from type T to type U
func Map[T any, U any](slice []T, f func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = f(v)
	}
	return result
}

// Filter extracts elements matching a predicate
func Filter[T any](slice []T, predicate func(T) bool) []T {
	var result []T
	for _, v := range slice {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

func If[T any](cond bool, if_b T, else_b T) T {
	if cond {
		return if_b
	} else {
		return else_b
	}
}

func f_vocab(path string) []string {
	if cont, err := os.ReadFile(path); err == nil {
		return strings.Split(strings.ToLower(string(cont)), " ")
	} else {
		return []string{}
	}
}

func d_vocab(path string) []string {
	ret := make([]string, 0)
	if members, err := os.ReadDir(path); err == nil {
		for _, v := range members {
			ret = append(ret, If(v.IsDir(), d_vocab(v.Name()), f_vocab(v.Name()))...)
		}
	}
	return ret
}

func build_vocab(cli CLI) []string {
	ret := make([]string, 0)
	for _, v := range cli.idict {

		if info, err := os.Stat(v); err == nil {
			ret = append(ret, If(info.IsDir(), d_vocab(info.Name()), f_vocab(info.Name()))...)
		} else if errors.Is(err, fs.ErrNotExist) {
			fmt.Println("Path does not exist")
		} else {
			fmt.Printf("Other Error: %v\n", err)
		}

	}
	return ret

}
