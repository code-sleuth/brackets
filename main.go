package main

import "fmt"

var validBraces map[string]any = map[string]any{
	"(": map[string]bool{
		"normal_bracket_opening": true,
	},
	")": map[string]bool{
		"normal_bracket_closing": true,
	},
	"{": map[string]bool{
		"curly_bracket_opening": true,
	},
	"}": map[string]bool{
		"curly_bracket_closing": true,
	},
	"[": map[string]bool{
		"square_bracket_opening": true,
	},
	"]": map[string]bool{
		"square_bracket_closing": true,
	},
}

// string containg characters '(', ')', '{', '}', '[' and ']'
func main() {
	fmt.Println("()     →", IsValid("()"))       // expected: true
	fmt.Println("()[]{} →", IsValid("()[]{}"))   // expected: true
	fmt.Println("(]     →", IsValid("(]"))       // expected: false
	fmt.Println("([)]   →", IsValid("([)]"))     // expected: false
	fmt.Println("{[]}   →", IsValid("{[]}"))     // expected: true
	fmt.Println("\"\"     →", IsValid(""))       // expected: true
}

func IsValid(s string) bool {
	// convert string into string list
	stringList := make([]string, 0)
	for _, c := range s {
		stringList = append(stringList, string(c))
	}

	// stack to track opening braces (needed to handle nested brackets)
	stack := make([]string, 0)

	// iterate through stringlist to process braces
	for _, c := range stringList {
		// get brace info
		brace, ok := validBraces[c]
		if !ok {
			continue
		}

		braceInfo := brace.(map[string]bool)

		// check if it's an opening brace
		if braceInfo["normal_bracket_opening"] || braceInfo["curly_bracket_opening"] || braceInfo["square_bracket_opening"] {
			// push opening brace onto stack
			stack = append(stack, c)
			continue
		}

		// it's a closing brace - check if we have a matching opening brace
		if len(stack) == 0 {
			return false
		}

		// pop the top of the stack
		top := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		// get corresponding closing brace for the opening brace on top of stack
		expectedClosingBrace := ""
		switch top {
		case "(":
			expectedClosingBrace = ")"
		case "{":
			expectedClosingBrace = "}"
		case "[":
			expectedClosingBrace = "]"
		}

		// check if the closing brace matches the expected one
		if c != expectedClosingBrace {
			return false
		}
	}

	// valid only if all opening braces were matched (stack is empty)
	return len(stack) == 0
}
