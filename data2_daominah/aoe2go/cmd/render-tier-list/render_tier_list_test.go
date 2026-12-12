package main

import (
	"fmt"
	"image/color"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

func TestParseRankingRows(t *testing.T) {
	// GIVEN a ranking file: a table with more columns than the tier list needs, then notes
	content := `| #  | Civilization | Unit                | Score  | HP  |
|----|--------------|---------------------|--------|-----|
| 1  | Magyars      | Elite Magyar Huszar | 13.53  | 110 |
| 2  | Italians     | Hussar              | 0      | 95  |
| 3  | Malay        | Light Cavalry       | -17.61 | 60  |

- [1] Magyars: a note | with a pipe
`

	// WHEN the tier list reads it
	rows, err := parseRankingRows(content)

	// THEN it gets every ranking row in order, with its civilization, unit and score
	if err != nil {
		t.Fatalf("error parseRankingRows: %v", err)
	}
	want := []rankingRow{
		{Civilization: "Magyars", Unit: "Elite Magyar Huszar", Score: 13.53},
		{Civilization: "Italians", Unit: "Hussar", Score: 0},
		{Civilization: "Malay", Unit: "Light Cavalry", Score: -17.61},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("got %+v, want %+v", rows, want)
	}
}

func TestBuildDraft(t *testing.T) {
	// GIVEN a ranking: 12 civilizations better than the standard unit, 1 standard, 1 worse,
	// and only the Magyar Huszar drawn on its shield
	rows := []rankingRow{{Civilization: "Magyars", Unit: "Elite Magyar Huszar", Score: 13.53}}
	for i := 2; i <= 12; i++ {
		rows = append(rows, rankingRow{Civilization: fmt.Sprintf("Civ%v", i), Unit: "Hussar", Score: 1})
	}
	rows = append(rows,
		rankingRow{Civilization: "Italians", Unit: "Hussar", Score: 0},
		rankingRow{Civilization: "Malay", Unit: "Light Cavalry", Score: -17.61})
	checkHasUnitImage := func(civilization string, unit string) (string, bool) {
		return "Magyar Huszar", civilization == "Magyars" && unit == "Elite Magyar Huszar"
	}

	// WHEN the draft is built
	draft := buildDraft("ranking_scout.md", rows, checkHasUnitImage)

	// THEN it is titled by the ranking file, tiers follow the score sign,
	// the Better tier continues in an unlabeled tier after 10 rows,
	// and the unique unit row names its unit without "Elite"
	want := "# ranking_scout.md\n\n## Better\n\n- Magyars: Magyar Huszar\n"
	for i := 2; i <= 10; i++ {
		want += fmt.Sprintf("- Civ%v\n", i)
	}
	want += "\n##\n\n- Civ11\n- Civ12\n\n## Standard\n\n- Italians\n\n## Worse\n\n- Malay\n"
	if draft != want {
		t.Errorf("got:\n%v\nwant:\n%v", draft, want)
	}
}

func TestParseTierFile(t *testing.T) {
	// GIVEN a tier file the user edited: a renamed tier, an unlabeled tier, a unique unit row
	content := "# ranking_scout.md\n\n## Uniquely Good\n\n- Magyars: Magyar Huszar\n- Poles: Winged Hussar\n\n##\n\n- Malay\n"

	// WHEN the picture step reads it
	got, err := parseTierFile(content)

	// THEN it gets the title, each tier with its label, and each icon with its optional unique unit
	if err != nil {
		t.Fatalf("error parseTierFile: %v", err)
	}
	want := tierFile{
		Title: "ranking_scout.md",
		Tiers: []tier{
			{Label: "Uniquely Good", Items: []tierItem{
				{Civilization: "Magyars", UniqueUnit: "Magyar Huszar", LineNumber: 5},
				{Civilization: "Poles", UniqueUnit: "Winged Hussar", LineNumber: 6},
			}},
			{Label: "", Items: []tierItem{{Civilization: "Malay", LineNumber: 10}}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseTierFileTypo(t *testing.T) {
	// GIVEN a tier file with a stray line, e.g. a forgotten "- "
	content := "# ranking_scout.md\n\n## Better\n\nMagyars\n"

	// WHEN the picture step reads it
	_, err := parseTierFile(content)

	// THEN it fails with the line number, instead of drawing a wrong picture
	if err == nil || !strings.Contains(err.Error(), "line 5") {
		t.Errorf("got error %v, want one naming line 5", err)
	}
}

func TestFindIconFile(t *testing.T) {
	// GIVEN the icons in the repo
	icons, err := loadIconFinder(findSourceDir())
	if err != nil {
		t.Fatalf("error loadIconFinder: %v", err)
	}

	// WHEN the picture step looks up a shield by the game name, and a unique unit
	hindustanis, errHindustanis := icons.findIconFile("Hindustanis", "")
	magyars, errMagyars := icons.findIconFile("Magyars", "Magyar Huszar")
	_, errTypo := icons.findIconFile("Magyar", "")

	// THEN it finds the shield under its internal name, the unit image,
	// and fails on a civilization name typo
	if errHindustanis != nil || !strings.HasSuffix(hindustanis, "indians.png") {
		t.Errorf("Hindustanis: got %v, %v", hindustanis, errHindustanis)
	}
	if errMagyars != nil || !strings.HasSuffix(magyars, "magyars_magyar_huszar_099.png") {
		t.Errorf("Magyars: got %v, %v", magyars, errMagyars)
	}
	if errTypo == nil {
		t.Errorf("Magyar: want an unknown civilization error")
	}
}

func TestCheckHasUnitImage(t *testing.T) {
	// GIVEN the icons in the repo
	icons, err := loadIconFinder(findSourceDir())
	if err != nil {
		t.Fatalf("error loadIconFinder: %v", err)
	}

	// WHEN the draft checks ranking units with an Elite prefix, a mode, and a generic unit
	ratha, isRatha := icons.CheckHasUnitImage("Bengalis", "Elite Ratha (Ranged)")
	huszar, isHuszar := icons.CheckHasUnitImage("Magyars", "Elite Magyar Huszar")
	_, isHussar := icons.CheckHasUnitImage("Magyars", "Hussar")

	// THEN the unique units get their image under the bare name, the generic unit does not
	if !isRatha || ratha != "Ratha" {
		t.Errorf("Bengalis Elite Ratha (Ranged): got %q, %v", ratha, isRatha)
	}
	if !isHuszar || huszar != "Magyar Huszar" {
		t.Errorf("Magyars Elite Magyar Huszar: got %q, %v", huszar, isHuszar)
	}
	if isHussar {
		t.Errorf("Magyars Hussar: want no unit image")
	}
}

func TestPickTierColor(t *testing.T) {
	// GIVEN a picture with 5 tiers
	count := 5

	// WHEN each tier gets its label color
	var got []color.NRGBA
	for i := range count {
		got = append(got, pickTierColor(i, count))
	}

	// THEN the best tier is green, the middle yellow, the worst red, blended between
	want := []color.NRGBA{
		{127, 255, 127, 255},
		{191, 255, 127, 255},
		{255, 255, 127, 255},
		{255, 191, 127, 255},
		{255, 127, 127, 255},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSplitTierLabelLines(t *testing.T) {
	// GIVEN a tier label font and a label column wide enough for "Standard Cavalry Archer",
	// fixed here so tuning the picture layout does not change the test
	regularFont, err := opentype.Parse(goregular.TTF)
	if err != nil {
		t.Fatalf("error opentype.Parse: %v", err)
	}
	face, err := opentype.NewFace(regularFont, &opentype.FaceOptions{Size: 24, DPI: 72})
	if err != nil {
		t.Fatalf("error opentype.NewFace: %v", err)
	}
	maxWidth := 264

	for _, c := range []struct {
		label string
		want  []string
	}{
		// WHEN the label fits on one line, THEN it stays on one line
		{"Standard Cavalry Archer", []string{"Standard Cavalry Archer"}},
		// WHEN the label has a double space, THEN it breaks there even though it fits
		{"Standard  Cavalry Archer", []string{"Standard", "Cavalry Archer"}},
		// WHEN the label has 3 spaces, THEN it breaks once, with no empty line
		{"Standard   Cavalry Archer", []string{"Standard", "Cavalry Archer"}},
		// WHEN a line is too wide, THEN it still wraps at spaces
		{"Bonus but missing ThumbRing/Bloodlines", []string{"Bonus but missing", "ThumbRing/Bloodlines"}},
	} {
		got := splitTierLabelLines(face, c.label, maxWidth)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("label %q: got %q, want %q", c.label, got, c.want)
		}
	}
}
