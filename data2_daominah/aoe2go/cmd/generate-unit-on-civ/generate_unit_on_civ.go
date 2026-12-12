// Command generate-unit-on-civ draws each unique unit icon, and each regional unit icon copied,
// on the shield of every civilization with that unit,
// into cmd/render-tier-list/icons/unit_on_civ, for the tier list of render-tier-list.
// A one-off preparation, already done: run it again only after the icons change (a game patch),
// then compress the result, see cmd/render-tier-list/icons/README.md.
package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/image/draw"
)

// Icon folders, relative to this source file:
const (
	civsDir          = "../render-tier-list/icons/civs"
	uniqueUnitsDir   = "../render-tier-list/icons/unique_units"
	regionalUnitsDir = "../render-tier-list/icons/regional_units"
	unitOnCivDir     = "../render-tier-list/icons/unit_on_civ"
	// gameCivilizationsFile pairs each civilization with its unique unit icons.
	gameCivilizationsFile = "../../data/dat_original_from_game/resources/_common/dat/civilizations.json"
	// gameTechTreesDir has a tech tree per civilization, listing the regional units it has.
	gameTechTreesDir = "../../data/dat_original_from_game/resources/_common/dat/CivTechTrees"
)

// Overlay knobs (edit before running):
const (
	// darknessCutoff: a pixel with every channel at or below it counts as icon background,
	// when it connects to the icon edge.
	// Chosen by eye: 12 leaves a faint square, higher eats dark mount heads.
	darknessCutoff = 16
	// unitSize is the unit icon size on the 416 x 416 shield, the game's native size.
	unitSize = 256
	// unitOffset puts the unit at the bottom right corner of the shield.
	unitOffset = 160
)

func main() {
	sourceDir := findSourceDir()
	count, err := buildUnitOnCivIcons(sourceDir)
	if err != nil {
		log.Fatalf("error buildUnitOnCivIcons: %v", err)
	}
	log.Printf("wrote %v images to %v", count, filepath.Clean(filepath.Join(sourceDir, unitOnCivDir)))
}

// buildUnitOnCivIcons writes unit_on_civ/{civ}_{unitName}_{iconId}.png
// for every unit icon copied, on each civilization with that unit, and returns the count written:
// a unique unit for the civilizations listing it in the game civilizations.json
// (Winged Hussar has 2, Lithuanians and Poles),
// a regional unit for the civilizations whose tech tree has it (Mounted Crossbowman has 15).
func buildUnitOnCivIcons(sourceDir string) (int, error) {
	uniqueCivs, err := readCivilizationsByIconID(filepath.Join(sourceDir, gameCivilizationsFile))
	if err != nil {
		return 0, fmt.Errorf("error readCivilizationsByIconID: %w", err)
	}
	regionalCivs, err := readRegionalCivilizationsByIconID(filepath.Join(sourceDir, gameTechTreesDir))
	if err != nil {
		return 0, fmt.Errorf("error readRegionalCivilizationsByIconID: %w", err)
	}
	outputDir := filepath.Join(sourceDir, unitOnCivDir)
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return 0, fmt.Errorf("error os.MkdirAll: %w", err)
	}
	count := 0
	for _, source := range []struct {
		dir          string
		civsByIconID map[string][]string
	}{{uniqueUnitsDir, uniqueCivs}, {regionalUnitsDir, regionalCivs}} {
		written, err := drawUnitsOnShields(sourceDir, source.dir, source.civsByIconID, outputDir)
		count += written
		if err != nil {
			return count, fmt.Errorf("error drawUnitsOnShields %v: %w", source.dir, err)
		}
	}
	return count, nil
}

// drawUnitsOnShields draws each unit icon of unitsDir on the shields of its civilizations.
func drawUnitsOnShields(sourceDir string, unitsDir string, civsByIconID map[string][]string,
	outputDir string) (int, error) {
	unitFiles, err := filepath.Glob(filepath.Join(sourceDir, unitsDir, "*.png"))
	if err != nil {
		return 0, fmt.Errorf("error filepath.Glob: %w", err)
	}
	count := 0
	for _, unitFile := range unitFiles {
		unitName := strings.TrimSuffix(filepath.Base(unitFile), ".png") // e.g. magyar_huszar_099
		iconID := unitName[strings.LastIndex(unitName, "_")+1:]
		civs := civsByIconID[iconID]
		if len(civs) == 0 {
			return count, fmt.Errorf("no civilization lists icon %v of %v", iconID, unitFile)
		}
		unit, err := readPNG(unitFile)
		if err != nil {
			return count, fmt.Errorf("error readPNG: %w", err)
		}
		unit = removeEdgeBlack(resizeTo(unit, unitSize))
		for _, civ := range civs {
			shieldFile := filepath.Join(sourceDir, civsDir, civ+".png")
			if _, err := os.Stat(shieldFile); err != nil {
				continue // a Return of Rome or Chronicles civilization, no shield copied
			}
			shield, err := readPNG(shieldFile)
			if err != nil {
				return count, fmt.Errorf("error readPNG: %w", err)
			}
			draw.Draw(shield, unit.Bounds().Add(image.Pt(unitOffset, unitOffset)), unit, image.Point{}, draw.Over)
			outputFile := filepath.Join(outputDir, civ+"_"+unitName+".png")
			if err := writePNG(outputFile, shield); err != nil {
				return count, fmt.Errorf("error writePNG: %w", err)
			}
			count++
		}
	}
	return count, nil
}

// readCivilizationsByIconID maps a unit icon ID, e.g. "099",
// to the lowercase internal names of the civilizations listing it, e.g. "magyars".
func readCivilizationsByIconID(civilizationsFile string) (map[string][]string, error) {
	content, err := os.ReadFile(civilizationsFile)
	if err != nil {
		return nil, fmt.Errorf("error os.ReadFile: %w", err)
	}
	var file struct {
		CivilizationList []struct {
			InternalName         string   `json:"internal_name"`
			UniqueUnitImagePaths []string `json:"unique_unit_image_paths"`
		} `json:"civilization_list"`
	}
	if err := json.Unmarshal(content, &file); err != nil {
		return nil, fmt.Errorf("error json.Unmarshal: %w", err)
	}
	civsByIconID := make(map[string][]string)
	for _, civ := range file.CivilizationList {
		for _, imagePath := range civ.UniqueUnitImagePaths {
			// e.g. /resources/uniticons/099_50730.png
			iconID, _, _ := strings.Cut(path.Base(imagePath), "_")
			civsByIconID[iconID] = append(civsByIconID[iconID], strings.ToLower(civ.InternalName))
		}
	}
	return civsByIconID, nil
}

// readRegionalCivilizationsByIconID maps a regional unit icon ID, e.g. "900" for Mounted Crossbowman,
// to the lowercase internal names of the civilizations whose tech tree has the unit.
func readRegionalCivilizationsByIconID(techTreesDir string) (map[string][]string, error) {
	files, err := filepath.Glob(filepath.Join(techTreesDir, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("error filepath.Glob: %w", err)
	}
	civsByIconID := make(map[string][]string)
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("error os.ReadFile: %w", err)
		}
		var techTree struct {
			CivTechTreeNodes []struct {
				NodeType     string `json:"Node Type"`
				NodeStatus   string `json:"Node Status"`
				PictureIndex int    `json:"Picture Index"`
			} `json:"civ_techs_units"`
		}
		if err := json.Unmarshal(content, &techTree); err != nil {
			return nil, fmt.Errorf("error json.Unmarshal %v: %w", file, err)
		}
		civ := strings.ToLower(strings.TrimSuffix(filepath.Base(file), ".json")) // e.g. BRITONS.json
		for _, node := range techTree.CivTechTreeNodes {
			if node.NodeType != "RegionalUnit" || node.NodeStatus == "NotAvailable" {
				continue
			}
			iconID := fmt.Sprintf("%03d", node.PictureIndex) // as in the file names, e.g. 040
			civsByIconID[iconID] = append(civsByIconID[iconID], civ)
		}
	}
	return civsByIconID, nil
}

// resizeTo scales a square image to size x size, only the 512 x 512 Dragon Ship in practice.
func resizeTo(img *image.NRGBA, size int) *image.NRGBA {
	if img.Bounds().Dx() == size && img.Bounds().Dy() == size {
		return img
	}
	resized := image.NewNRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(resized, resized.Bounds(), img, img.Bounds(), draw.Src, nil)
	return resized
}

// removeEdgeBlack makes the game icon's black background transparent.
// Only near-black pixels connected to the icon edge are removed,
// so dark parts inside the unit (a face shadow, a black horse) stay.
// The removal mask is slightly blurred to soften the cut outline.
func removeEdgeBlack(img *image.NRGBA) *image.NRGBA {
	width, height := img.Bounds().Dx(), img.Bounds().Dy()
	mask := make([]float64, width*height)
	isSeen := make([]bool, width*height)
	var stack []image.Point
	for x := 0; x < width; x++ {
		stack = append(stack, image.Pt(x, 0), image.Pt(x, height-1))
	}
	for y := 0; y < height; y++ {
		stack = append(stack, image.Pt(0, y), image.Pt(width-1, y))
	}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if p.X < 0 || p.X >= width || p.Y < 0 || p.Y >= height || isSeen[p.Y*width+p.X] {
			continue
		}
		isSeen[p.Y*width+p.X] = true
		c := img.NRGBAAt(p.X, p.Y)
		if max(c.R, c.G, c.B) > darknessCutoff {
			continue
		}
		mask[p.Y*width+p.X] = 255
		stack = append(stack, image.Pt(p.X+1, p.Y), image.Pt(p.X-1, p.Y), image.Pt(p.X, p.Y+1), image.Pt(p.X, p.Y-1))
	}
	mask = blurGaussian(mask, width, height, 1.0)

	out := image.NewNRGBA(img.Bounds())
	copy(out.Pix, img.Pix)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			i := out.PixOffset(x, y) + 3
			out.Pix[i] = uint8(max(0, float64(out.Pix[i])-math.Round(mask[y*width+x])))
		}
	}
	return out
}

// blurGaussian blurs a grayscale plane with a separable Gaussian kernel.
func blurGaussian(plane []float64, width, height int, sigma float64) []float64 {
	radius := int(math.Ceil(3 * sigma))
	kernel := make([]float64, 2*radius+1)
	sum := 0.0
	for i := range kernel {
		d := float64(i - radius)
		kernel[i] = math.Exp(-d * d / (2 * sigma * sigma))
		sum += kernel[i]
	}
	for i := range kernel {
		kernel[i] /= sum
	}
	horizontal := make([]float64, len(plane))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			v := 0.0
			for k, weight := range kernel {
				sx := min(max(x+k-radius, 0), width-1)
				v += weight * plane[y*width+sx]
			}
			horizontal[y*width+x] = v
		}
	}
	out := make([]float64, len(plane))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			v := 0.0
			for k, weight := range kernel {
				sy := min(max(y+k-radius, 0), height-1)
				v += weight * horizontal[sy*width+x]
			}
			out[y*width+x] = v
		}
	}
	return out
}

// readPNG decodes a PNG, palette or not, into a fresh NRGBA image.
func readPNG(file string) (*image.NRGBA, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, fmt.Errorf("error os.Open: %w", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("error png.Decode %v: %w", file, err)
	}
	out := image.NewNRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
	draw.Draw(out, out.Bounds(), img, img.Bounds().Min, draw.Src)
	return out, nil
}

// writePNG encodes full color; the repo copy is then compressed to a 256-color palette,
// see icons/README.md.
func writePNG(file string, img image.Image) error {
	f, err := os.Create(file)
	if err != nil {
		return fmt.Errorf("error os.Create: %w", err)
	}
	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(f, img); err != nil {
		f.Close()
		return fmt.Errorf("error png.Encode: %w", err)
	}
	return f.Close()
}

// findSourceDir returns the directory of this source file, the base of the icon folders.
func findSourceDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Dir(file)
}
