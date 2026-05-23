package sanitize

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type SanitizeResult struct {
	InputFile   string
	OutputFile  string
	InputLines  int
	OutputLines int
	Removed     []RemovedLine
}

type RemovedLine struct {
	LineNumber int
	Content    string
	Reason     string
}

func SanitizeSchema(inputPath, outputPath string, config *PatternsConfig) (*SanitizeResult, error) {
	input, err := os.Open(inputPath)
	if err != nil {
		return nil, fmt.Errorf("cannot open input file %s: %w", inputPath, err)
	}
	defer input.Close()

	output, err := os.Create(outputPath)
	if err != nil {
		return nil, fmt.Errorf("cannot create output file %s: %w", outputPath, err)
	}
	defer output.Close()

	compiled, err := config.Compile()
	if err != nil {
		return nil, err
	}

	result := &SanitizeResult{
		InputFile:  inputPath,
		OutputFile: outputPath,
	}

	scanner := bufio.NewScanner(input)
	writer := bufio.NewWriter(output)
	lineNo := 0

	for scanner.Scan() {
		line := scanner.Text()
		lineNo++

		shouldRemove := false
		var matchedReason string

		for i, re := range compiled {
			if re.MatchString(strings.TrimSpace(line)) {
				shouldRemove = true
				if i < len(config.RemoveLines) {
					matchedReason = config.RemoveLines[i].Reason
				}
				break
			}
		}

		if shouldRemove {
			result.Removed = append(result.Removed, RemovedLine{
				LineNumber: lineNo,
				Content:    line,
				Reason:     matchedReason,
			})
			continue
		}

		result.OutputLines++
		fmt.Fprintln(writer, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading input: %w", err)
	}

	if err := writer.Flush(); err != nil {
		return nil, fmt.Errorf("error writing output: %w", err)
	}

	result.InputLines = lineNo

	return result, nil
}
