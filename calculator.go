package main

import (
	"fmt" //format/print
	"os" //stdin/out, file args
	"strconv" //Parse float
	//"math" //math itself
	"bufio" //buffered I/O
	"strings" //string helpers
	//"errors" // build error vals
	//"unicode" //predicates like unicode.IsDigit
)
func addTwo(line string) (float64, error){
	tokens := strings.Fields(line)
	if len(tokens) == 0 {return 0, fmt.Errorf("empty input")}
	val,err := strconv.ParseFloat(tokens[0], 64)
	if err != nil {return 0, fmt.Errorf("expression must start with a number: %q", tokens[0])}
	for i := 1; i < len(tokens); i += 2 {
		op := tokens[i]
		if i+1 >= len(tokens) {return 0, fmt.Errorf("dangling operator: %q", op)}
		numStr := tokens[i+1]
		num, err := strconv.ParseFloat(numStr, 64)
		if err != nil {return 0, fmt.Errorf("bad number: %q", numStr)}
		switch op {
		case "+": val += num
		case "-": val -= num
		case "*": val *= num
		case "/": if num == 0 { return 0, fmt.Errorf("division by zero")}
			val /= num
		default: return 0, fmt.Errorf("Unknown operator: %q", op)
		}
	}
	return val, nil
}

func main () {
	in := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print(">")
		if !in.Scan() {
			break
		}
		line := strings.TrimSpace(in.Text())

		if line == "" || strings.EqualFold(line, "exit") { 
			if line == "" {
				continue
			}
		break
		}
	res, err := addTwo(line)
	if err != nil {
		fmt.Println("Error:", err)
		continue
	}
	fmt.Println(res)
	}
	
}