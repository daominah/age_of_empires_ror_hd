package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// writeDraft writes tier_list_draft.md next to the ranking file, and returns its path.
// It refuses to overwrite an existing draft unless isForce, so a re-run never loses hand-made tiers.
func writeDraft(rankingFile string, isForce bool, icons iconFinder) (string, error) {
	content, err := os.ReadFile(rankingFile)
	if err != nil {
		return "", fmt.Errorf("error os.ReadFile: %w", err)
	}
	rows, err := parseRankingRows(string(content))
	if err != nil {
		return "", fmt.Errorf("error parseRankingRows %v: %w", rankingFile, err)
	}
	draft := buildDraft(filepath.Base(rankingFile), rows, icons.CheckHasUnitImage)
	outputPath := filepath.Join(filepath.Dir(rankingFile), draftFileName)
	if _, err := os.Stat(outputPath); err == nil && !isForce {
		return "", fmt.Errorf("%v exists, add -force to overwrite it", outputPath)
	}
	if err := os.WriteFile(outputPath, []byte(draft), 0o644); err != nil {
		return "", fmt.Errorf("error os.WriteFile: %w", err)
	}
	return outputPath, nil
}

// parseRankingRows reads the ranking Markdown table, the columns found by header name.
func parseRankingRows(content string) ([]rankingRow, error) {
	var rows []rankingRow
	columns := map[string]int{}
	for line := range strings.SplitSeq(content, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			if len(rows) > 0 {
				break // the table ended, notes follow
			}
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		if len(columns) == 0 {
			for i, cell := range cells {
				columns[cell] = i
			}
			for _, name := range []string{"Civilization", "Unit", "Score"} {
				if _, isFound := columns[name]; !isFound {
					return nil, fmt.Errorf("no %q column in the table header: %v", name, line)
				}
			}
			continue
		}
		if strings.HasPrefix(cells[0], "-") {
			continue // the header separator line
		}
		score, err := strconv.ParseFloat(cells[columns["Score"]], 64)
		if err != nil {
			return nil, fmt.Errorf("error strconv.ParseFloat score of %v: %w", line, err)
		}
		rows = append(rows, rankingRow{
			Civilization: cells[columns["Civilization"]],
			Unit:         cells[columns["Unit"]],
			Score:        score,
		})
	}
	if len(rows) == 0 {
		return nil, errors.New("no ranking table found")
	}
	return rows, nil
}

// buildDraft writes every ranking row in ranking order, in 3 suggested tiers by score:
// Better above 0, Standard at 0, Worse below 0.
// A tier longer than maxTierLength continues in tiers with an empty label.
// checkHasUnitImage tells whether a row gets its unit drawn on the shield,
// and the unit name to write.
func buildDraft(title string, rows []rankingRow,
	checkHasUnitImage func(civilization string, unit string) (string, bool)) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %v\n", title)
	previousLabel, tierLength := "", 0
	for _, row := range rows {
		label := labelStandard
		switch {
		case row.Score > 0:
			label = labelBetter
		case row.Score < 0:
			label = labelWorse
		}
		switch {
		case label != previousLabel:
			fmt.Fprintf(&b, "\n## %v\n\n", label)
			previousLabel, tierLength = label, 0
		case tierLength == maxTierLength:
			b.WriteString("\n##\n\n")
			tierLength = 0
		}
		item := row.Civilization
		if unitName, isFound := checkHasUnitImage(row.Civilization, row.Unit); isFound {
			item += ": " + unitName
		}
		fmt.Fprintf(&b, "- %v\n", item)
		tierLength++
	}
	return b.String()
}

// rankingRow is the part of a ranking table row the tier list uses.
type rankingRow struct {
	Civilization string
	Unit         string
	Score        float64
}
