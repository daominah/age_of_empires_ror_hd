// Command render-tier-list draws a TierMaker-style tier list picture from a ranking,
// one civilization shield per ranking row.
//
// Steps, run from the module root:
//
//	go run ./cmd/render-tier-list draft {rankingFile} [-force]
//	go run ./cmd/render-tier-list render {tierFile}
//	go run ./cmd/render-tier-list
//
// Without arguments it renders defaultTierFile, the tier list being tuned.
// draft writes tier_list_draft.md next to the ranking, with suggested tiers;
// edit its tiers by hand, then render writes tier_list.png next to it.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/daominah/age_of_empires_ror_hd/data2_daominah/aoe2go/data"
)

// Files, the folders relative to this source file:
const (
	draftFileName = "tier_list_draft.md"
	imageFileName = "tier_list.png"
	civsDir       = "icons/civs"
	unitOnCivDir  = "icons/unit_on_civ"
	// gameCivilizationsFile maps a civilization name string to its internal name, the shield file name.
	gameCivilizationsFile = "../../data/dat_original_from_game/resources/_common/dat/civilizations.json"
)

// defaultTierFile is rendered when run without arguments (edit to switch the tier list being tuned),
// relative to this source file.
const defaultTierFile = "../ranking-cavalry-archer/" + draftFileName

// Draft knobs (edit before running):
const (
	// maxTierLength breaks a longer suggested tier into more tiers, so the picture stays narrow.
	maxTierLength = 10
)

// Suggested tier labels, by score: a score 0 unit has no civilization bonus.
const (
	labelBetter   = "Better"
	labelStandard = "Standard"
	labelWorse    = "Worse"
)

const usage = "usage: render-tier-list [draft {rankingFile} [-force] | render {tierFile}]"

func main() {
	sourceDir := findSourceDir()
	args := os.Args[1:]
	if len(args) == 0 {
		args = []string{"render", filepath.Join(sourceDir, defaultTierFile)}
	}
	if len(args) < 2 {
		log.Fatal(usage)
	}
	icons, err := loadIconFinder(sourceDir)
	if err != nil {
		log.Fatalf("error loadIconFinder: %v", err)
	}
	switch args[0] {
	case "draft":
		isForce := len(args) > 2 && args[2] == "-force"
		outputPath, err := writeDraft(args[1], isForce, icons)
		if err != nil {
			log.Fatalf("error writeDraft: %v", err)
		}
		log.Printf("wrote %v, edit its tiers then run: render-tier-list render %v", outputPath, outputPath)
	case "render":
		outputPath, tierFile, err := writeImage(args[1], icons)
		if err != nil {
			log.Fatalf("error writeImage: %v", err)
		}
		iconCount := 0
		for _, t := range tierFile.Tiers {
			iconCount += len(t.Items)
		}
		log.Printf("wrote %v: %v tiers, %v icons", outputPath, len(tierFile.Tiers), iconCount)
	default:
		log.Fatal(usage)
	}
}

// findSourceDir returns the directory of this source file, where the icons live.
func findSourceDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Dir(file)
}

// loadIconFinder reads the civilization names from the game files,
// and the icon file names from the icons folders.
func loadIconFinder(sourceDir string) (iconFinder, error) {
	content, err := os.ReadFile(filepath.Join(sourceDir, gameCivilizationsFile))
	if err != nil {
		return iconFinder{}, fmt.Errorf("error os.ReadFile: %w", err)
	}
	var file struct {
		CivilizationList []struct {
			InternalName string `json:"internal_name"`
			NameStringID int    `json:"name_string_id"`
		} `json:"civilization_list"`
	}
	if err := json.Unmarshal(content, &file); err != nil {
		return iconFinder{}, fmt.Errorf("error json.Unmarshal: %w", err)
	}
	gameStrings := make(map[string]string)
	for _, match := range gameStringLine.FindAllStringSubmatch(string(data.GameStringsEnglish), -1) {
		gameStrings[match[1]] = match[2]
	}
	finder := iconFinder{
		internalNames:  make(map[string]string),
		unitOnCivFiles: make(map[string]string),
		civsDir:        filepath.Join(sourceDir, civsDir),
	}
	for _, civ := range file.CivilizationList {
		name := gameStrings[fmt.Sprint(civ.NameStringID)]
		internalName := strings.ToLower(civ.InternalName)
		if _, err := os.Stat(filepath.Join(finder.civsDir, internalName+".png")); err != nil {
			continue // no shield copied: Gaia, Return of Rome and Chronicles civilizations
		}
		finder.internalNames[name] = internalName
	}
	unitFiles, err := filepath.Glob(filepath.Join(sourceDir, unitOnCivDir, "*.png"))
	if err != nil {
		return iconFinder{}, fmt.Errorf("error filepath.Glob: %w", err)
	}
	for _, f := range unitFiles {
		// e.g. magyars_magyar_huszar_099.png, keyed magyars_magyar_huszar
		name := strings.TrimSuffix(filepath.Base(f), ".png")
		finder.unitOnCivFiles[name[:strings.LastIndex(name, "_")]] = f
	}
	return finder, nil
}

// iconFinder finds the icon file of a tier list item.
type iconFinder struct {
	// internalNames maps a civilization name, e.g. "Hindustanis", to its shield file name, "indians".
	internalNames map[string]string
	// unitOnCivFiles maps {civ}_{unitName}, e.g. "magyars_magyar_huszar", to its image path.
	unitOnCivFiles map[string]string
	civsDir        string
}

// findIconFile returns the unit_on_civ image when a unique unit is given, else the plain shield.
func (f iconFinder) findIconFile(civilization string, uniqueUnit string) (string, error) {
	internalName, isFound := f.internalNames[civilization]
	if !isFound {
		return "", fmt.Errorf("unknown civilization %q", civilization)
	}
	if uniqueUnit == "" {
		return filepath.Join(f.civsDir, internalName+".png"), nil
	}
	file, isFound := f.unitOnCivFiles[internalName+"_"+toSnakeCase(uniqueUnit)]
	if !isFound {
		return "", fmt.Errorf("no unit_on_civ image for %v: %v", civilization, uniqueUnit)
	}
	return file, nil
}

// CheckHasUnitImage tells whether the unit has a unit_on_civ image for the civilization,
// and returns the unit name to write in the draft.
// The name drops the Elite prefix and the mode, as the icon files do:
// "Elite Ratha (Ranged)" matches bengalis_ratha_389.png.
func (f iconFinder) CheckHasUnitImage(civilization string, unit string) (string, bool) {
	baseName := strings.TrimPrefix(unitMode.ReplaceAllString(unit, ""), "Elite ")
	internalName, isFound := f.internalNames[civilization]
	if !isFound {
		return "", false
	}
	_, isFound = f.unitOnCivFiles[internalName+"_"+toSnakeCase(baseName)]
	return baseName, isFound
}

// toSnakeCase turns a unit name into its icon file form, e.g. "Magyar Huszar" to "magyar_huszar".
func toSnakeCase(name string) string {
	return nonWordRun.ReplaceAllString(strings.ToLower(strings.TrimSpace(name)), "_")
}

// gameStringLine matches a line of the game strings file, e.g. `5661 "Hussar"`.
var gameStringLine = regexp.MustCompile(`(?m)^(\d+)\s+"(.*)"\r?$`)

// unitMode matches a mode suffix of a unit name, e.g. " (Ranged)" of "Elite Ratha (Ranged)".
var unitMode = regexp.MustCompile(`\s*\(.*\)\s*$`)

// nonWordRun matches the spaces and punctuation between words of a unit name.
var nonWordRun = regexp.MustCompile(`[^a-z0-9]+`)
