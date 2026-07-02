package cli

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/Mimist-Illusionard/riskcfg/internal/parser"
	"github.com/Mimist-Illusionard/riskcfg/internal/problem"
	"github.com/Mimist-Illusionard/riskcfg/internal/rules"
	"github.com/Mimist-Illusionard/riskcfg/internal/tree"
)

func Run(silent bool) error {
	input := bufio.NewScanner(os.Stdin)

	input.Buffer(make([]byte, 1024), 1024*1024)

	var buffer bytes.Buffer

	fmt.Println("stdin mode enabled")
	fmt.Println("Enter YAML/JSON config. Empty line = analyze. Type :q to quit.")
	fmt.Println()

	for {
		fmt.Print("> ")

		if !input.Scan() {
			if buffer.Len() > 0 {
				err := analyzeInput(buffer.Bytes(), silent)
				if err != nil && !silent {
					return err
				}
			}

			if err := input.Err(); err != nil {
				return fmt.Errorf("read stdin: %w", err)
			}

			return nil
		}

		line := input.Text()

		if line == ":q" || line == ":quit" || line == "exit" {
			return nil
		}

		if strings.TrimSpace(line) == "" {
			if buffer.Len() == 0 {
				continue
			}

			err := analyzeInput(buffer.Bytes(), silent)
			if err != nil && !silent {
				return err
			}

			buffer.Reset()

			fmt.Println()
			continue
		}

		buffer.WriteString(line)
		buffer.WriteByte('\n')
	}
}

func ScanTree(tree *tree.Node) []problem.Problem {
	r := rules.NewRegistry()
	r.RegisterRules(rules.DefaultRegistry())

	return Scan(r, tree)
}

func analyzeInput(data []byte, silent bool) error {
	tree, err := parser.ParseBytes(data)
	if err != nil {
		fmt.Printf("[PARSE ERROR] %v\n", err)
		return nil
	}

	problems := ScanTree(tree)

	if len(problems) == 0 {
		fmt.Println("No problems found.")
		return nil
	}

	for _, p := range problems {
		fmt.Println(p.String())
	}

	if !silent {
		return fmt.Errorf("ERROR: found %d problem(s).", len(problems))
	}

	return nil
}
