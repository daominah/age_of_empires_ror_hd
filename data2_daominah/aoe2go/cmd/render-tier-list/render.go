package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Picture layout in pixels, close to the TierMaker sample.
// Each tier is a row: the tier label on the colored left column,
// then one cell per item, its icon with the item name over the icon bottom:
// the unique unit name for a shield with its unique unit, the civilization name otherwise
// and for a unit that many civilizations share.
const (
	tierHeight     = 160
	separatorWidth = 2 // the black line between tiers, and between the label column and the cells
	// minColumns keeps the picture from being narrower than a 10-icon tier.
	minColumns = 10

	// The tier label column, e.g. "Standard Cavalry Archer", wrapped to fit the width.
	tierLabelWidth    = 260
	tierLabelFontSize = 22

	// A civilization cell.
	cellWidth           = 160
	iconSize            = 128
	iconTop             = 6   // gap from the tier top to the icon
	itemNameBaseline    = 150 // from the tier top, so the name sits over the icon bottom
	itemNameFontSize    = 22  // the largest size, shrunk until a long name fits the cell
	itemNameMinFontSize = 16  // below this, a long name wraps on two lines instead of shrinking more

	// isTitleDrawn adds a strip under the tiers holding the tier file's H1 title.
	isTitleDrawn       = false
	titleStripHeight   = 56
	titleStripFontSize = 30
)

// sharedUnits are drawn on the shield like a unique unit, but many civilizations have them,
// so their cells keep the civilization name to tell them apart.
var sharedUnits = map[string]bool{
	"Mounted Crossbowman":       true,
	"Heavy Mounted Crossbowman": true,
}

var (
	backgroundColor = color.NRGBA{64, 64, 64, 255}
	separatorColor  = color.NRGBA{0, 0, 0, 255}
	tierLabelColor  = color.NRGBA{34, 34, 34, 255}
	titleStripColor = color.NRGBA{110, 110, 110, 255}
	// tierGradient: the best tier is green, the middle yellow, the worst red,
	// in the sample's pastel tones, the tiers between blended gradually.
	tierGradient = []color.NRGBA{
		{127, 255, 127, 255}, // green
		{255, 255, 127, 255}, // yellow
		{255, 127, 127, 255}, // red
	}
)

// writeImage draws the tier file into tier_list.png next to it, and returns the path.
func writeImage(tierFilePath string, icons iconFinder) (string, tierFile, error) {
	content, err := os.ReadFile(tierFilePath)
	if err != nil {
		return "", tierFile{}, fmt.Errorf("error os.ReadFile: %w", err)
	}
	tiers, err := parseTierFile(string(content))
	if err != nil {
		return "", tierFile{}, fmt.Errorf("error parseTierFile %v: %w", tierFilePath, err)
	}
	img, err := drawTierList(tiers, icons)
	if err != nil {
		return "", tiers, fmt.Errorf("error drawTierList %v: %w", tierFilePath, err)
	}
	outputPath := filepath.Join(filepath.Dir(tierFilePath), imageFileName)
	f, err := os.Create(outputPath)
	if err != nil {
		return "", tiers, fmt.Errorf("error os.Create: %w", err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return "", tiers, fmt.Errorf("error png.Encode: %w", err)
	}
	return outputPath, tiers, f.Close()
}

// parseTierFile reads the tier file:
// `# {title}`, then per tier a `## {label}` line (the label may be empty)
// and its `- {CivName}` or `- {CivName}: {UniqueUnitName}` lines.
func parseTierFile(content string) (tierFile, error) {
	var result tierFile
	for i, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		lineNumber := i + 1
		switch {
		case line == "":
		case line == "##" || strings.HasPrefix(line, "## "):
			result.Tiers = append(result.Tiers, tier{Label: strings.TrimSpace(strings.TrimPrefix(line, "##"))})
		case strings.HasPrefix(line, "# "):
			result.Title = strings.TrimSpace(strings.TrimPrefix(line, "# "))
		case strings.HasPrefix(line, "- "):
			if len(result.Tiers) == 0 {
				return tierFile{}, fmt.Errorf("line %v: an item before the first ## tier heading", lineNumber)
			}
			civilization, uniqueUnit, _ := strings.Cut(strings.TrimPrefix(line, "- "), ":")
			item := tierItem{
				Civilization: strings.TrimSpace(civilization),
				UniqueUnit:   strings.TrimSpace(uniqueUnit),
				LineNumber:   lineNumber,
			}
			if item.Civilization == "" {
				return tierFile{}, fmt.Errorf("line %v: no civilization name", lineNumber)
			}
			last := &result.Tiers[len(result.Tiers)-1]
			last.Items = append(last.Items, item)
		default:
			return tierFile{}, fmt.Errorf("line %v: expected `## {label}` or `- {CivName}`, got %q", lineNumber, line)
		}
	}
	if len(result.Tiers) == 0 {
		return tierFile{}, errors.New("no ## tier heading")
	}
	return result, nil
}

// drawTierList draws one row per tier: the colored label cell, then the icons with their names.
func drawTierList(tiers tierFile, icons iconFinder) (*image.NRGBA, error) {
	columns := minColumns
	for _, t := range tiers.Tiers {
		columns = max(columns, len(t.Items))
	}
	width := tierLabelWidth + separatorWidth + columns*cellWidth
	tiersHeight := len(tiers.Tiers)*(tierHeight+separatorWidth) - separatorWidth
	height := tiersHeight
	if isTitleDrawn && tiers.Title != "" {
		height += separatorWidth + titleStripHeight
	}
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), image.NewUniform(separatorColor), image.Point{}, draw.Src)

	boldFont, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return nil, fmt.Errorf("error opentype.Parse gobold: %w", err)
	}
	regularFont, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return nil, fmt.Errorf("error opentype.Parse goregular: %w", err)
	}
	tierLabelFace, err := opentype.NewFace(regularFont, &opentype.FaceOptions{Size: tierLabelFontSize, DPI: 72})
	if err != nil {
		return nil, fmt.Errorf("error opentype.NewFace: %w", err)
	}

	for i, t := range tiers.Tiers {
		top := i * (tierHeight + separatorWidth)
		tierLabelCell := image.Rect(0, top, tierLabelWidth, top+tierHeight)
		draw.Draw(img, tierLabelCell, image.NewUniform(pickTierColor(i, len(tiers.Tiers))), image.Point{}, draw.Src)
		drawTierLabel(img, tierLabelFace, t.Label, tierLabelCell)
		iconsArea := image.Rect(tierLabelWidth+separatorWidth, top, width, top+tierHeight)
		draw.Draw(img, iconsArea, image.NewUniform(backgroundColor), image.Point{}, draw.Src)

		for j, item := range t.Items {
			iconFile, err := icons.findIconFile(item.Civilization, item.UniqueUnit)
			if err != nil {
				return nil, fmt.Errorf("line %v: %w", item.LineNumber, err)
			}
			icon, err := readPNG(iconFile)
			if err != nil {
				return nil, fmt.Errorf("error readPNG: %w", err)
			}
			left := iconsArea.Min.X + j*cellWidth
			iconRect := image.Rect(0, 0, iconSize, iconSize).Add(image.Pt(left+(cellWidth-iconSize)/2, top+iconTop))
			draw.CatmullRom.Scale(img, iconRect, icon, icon.Bounds(), draw.Over, nil)
			name := item.Civilization
			if item.UniqueUnit != "" && !sharedUnits[item.UniqueUnit] {
				name = item.UniqueUnit
			}
			if err := drawItemName(img, boldFont, name, left, top+itemNameBaseline); err != nil {
				return nil, fmt.Errorf("error drawItemName: %w", err)
			}
		}
	}

	if isTitleDrawn && tiers.Title != "" {
		titleArea := image.Rect(0, tiersHeight+separatorWidth, width, height)
		draw.Draw(img, titleArea, image.NewUniform(titleStripColor), image.Point{}, draw.Src)
		titleFace, err := opentype.NewFace(boldFont, &opentype.FaceOptions{Size: titleStripFontSize, DPI: 72})
		if err != nil {
			return nil, fmt.Errorf("error opentype.NewFace: %w", err)
		}
		drawer := font.Drawer{Dst: img, Src: image.NewUniform(color.White), Face: titleFace}
		x := (width - drawer.MeasureString(tiers.Title).Ceil()) / 2
		y := titleArea.Min.Y + (titleStripHeight+titleFace.Metrics().CapHeight.Ceil())/2
		drawer.Dot = fixed.P(x, y)
		drawer.DrawString(tiers.Title)
	}
	return img, nil
}

// pickTierColor returns the label color of tier index of count tiers, top to bottom,
// along the green, yellow, red gradient.
func pickTierColor(index int, count int) color.NRGBA {
	if count <= 1 {
		return tierGradient[0]
	}
	position := float64(index) / float64(count-1) * float64(len(tierGradient)-1)
	segment := min(int(position), len(tierGradient)-2)
	fraction := position - float64(segment)
	from, to := tierGradient[segment], tierGradient[segment+1]
	blend := func(a, b uint8) uint8 {
		return uint8(math.Round(float64(a) + (float64(b)-float64(a))*fraction))
	}
	return color.NRGBA{blend(from.R, to.R), blend(from.G, to.G), blend(from.B, to.B), 255}
}

// drawTierLabel writes the tier label centered in its cell, wrapped at spaces to fit the width.
func drawTierLabel(img *image.NRGBA, face font.Face, label string, cell image.Rectangle) {
	if label == "" {
		return
	}
	lines := splitTierLabelLines(face, label, cell.Dx()-16)
	lineHeight := face.Metrics().Height.Ceil() + 4
	ascent := face.Metrics().Ascent.Ceil()
	y := cell.Min.Y + (cell.Dy()-len(lines)*lineHeight)/2 + ascent
	drawer := font.Drawer{Dst: img, Src: image.NewUniform(tierLabelColor), Face: face}
	for _, line := range lines {
		x := cell.Min.X + (cell.Dx()-drawer.MeasureString(line).Ceil())/2
		drawer.Dot = fixed.P(x, y)
		drawer.DrawString(line)
		y += lineHeight
	}
}

// splitTierLabelLines breaks the tier label into lines:
// at each double space written in the tier file, e.g. "Standard  Mounted Crossbowman",
// which a Markdown viewer shows as one space, so the draft still reads well,
// then at single spaces where a line is wider than maxWidth.
func splitTierLabelLines(face font.Face, label string, maxWidth int) []string {
	var lines []string
	for part := range strings.SplitSeq(label, "  ") {
		isPartStarted := false
		for word := range strings.FieldsSeq(part) {
			if isPartStarted {
				candidate := lines[len(lines)-1] + " " + word
				if font.MeasureString(face, candidate).Ceil() <= maxWidth {
					lines[len(lines)-1] = candidate
					continue
				}
			}
			lines = append(lines, word)
			isPartStarted = true
		}
	}
	return lines
}

// drawItemName writes the item name in white with a black outline, centered in its cell,
// the font shrunk until the name fits the cell.
// A name too long for one line at itemNameMinFontSize, e.g. "Heavy Mounted Crossbowman",
// wraps on two lines, the last line on the baseline.
func drawItemName(img *image.NRGBA, boldFont *opentype.Font, name string, cellLeft int, baseline int) error {
	maxWidth := cellWidth - 6
	lines := []string{name}
	var face font.Face
	for size := float64(itemNameFontSize); ; size-- {
		var err error
		face, err = opentype.NewFace(boldFont, &opentype.FaceOptions{Size: size, DPI: 72})
		if err != nil {
			return fmt.Errorf("error opentype.NewFace: %w", err)
		}
		if len(lines) == 1 && size < itemNameMinFontSize && strings.Contains(name, " ") {
			lines = splitNameInTwo(face, name)
		}
		isFit := true
		for _, line := range lines {
			if font.MeasureString(face, line).Ceil() > maxWidth {
				isFit = false
			}
		}
		if isFit || size <= 12 {
			break
		}
	}
	lineHeight := face.Metrics().Height.Ceil()
	for i, line := range lines {
		drawOutlinedText(img, face, line, cellLeft, baseline-(len(lines)-1-i)*lineHeight)
	}
	return nil
}

// splitNameInTwo breaks the name at the space that makes the longer line the shortest.
func splitNameInTwo(face font.Face, name string) []string {
	words := strings.Fields(name)
	best, bestWidth := []string{name}, -1
	for i := 1; i < len(words); i++ {
		first, second := strings.Join(words[:i], " "), strings.Join(words[i:], " ")
		width := max(font.MeasureString(face, first).Ceil(), font.MeasureString(face, second).Ceil())
		if bestWidth < 0 || width < bestWidth {
			best, bestWidth = []string{first, second}, width
		}
	}
	return best
}

// drawOutlinedText writes one line in white with a black outline, centered in its cell.
func drawOutlinedText(img *image.NRGBA, face font.Face, text string, cellLeft int, baseline int) {
	drawer := font.Drawer{Dst: img, Face: face}
	x := cellLeft + (cellWidth-drawer.MeasureString(text).Ceil())/2
	drawer.Src = image.NewUniform(color.Black)
	for dx := -2; dx <= 2; dx++ {
		for dy := -2; dy <= 2; dy++ {
			drawer.Dot = fixed.P(x+dx, baseline+dy)
			drawer.DrawString(text)
		}
	}
	drawer.Src = image.NewUniform(color.White)
	drawer.Dot = fixed.P(x, baseline)
	drawer.DrawString(text)
}

// readPNG decodes a PNG file.
func readPNG(file string) (image.Image, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, fmt.Errorf("error os.Open: %w", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("error png.Decode %v: %w", file, err)
	}
	return img, nil
}

// tierFile is the parsed tier_list_draft.md.
type tierFile struct {
	Title string // the ranking file name at first, drawn under the tiers only if isTitleDrawn
	Tiers []tier
}

// tier is one row of the picture.
type tier struct {
	Label string
	Items []tierItem
}

// tierItem is one icon: the plain shield, or the shield with its unique unit.
type tierItem struct {
	Civilization string
	UniqueUnit   string
	LineNumber   int
}
