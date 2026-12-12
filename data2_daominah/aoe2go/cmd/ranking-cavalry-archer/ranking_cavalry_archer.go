// Command ranking-cavalry-archer writes the AoE2 DE civilizations ranked by their fully upgraded cavalry archer line unit,
// as a Markdown table next to its source file, one row per civilization, plus extra rows for unique cavalry archers.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/daominah/age_of_empires_ror_hd/data2_daominah/aoe2go/data"
	"github.com/daominah/age_of_empires_ror_hd/data2_daominah/aoe2go/logic"
)

// outputFileName is the Markdown table written next to this source file.
const outputFileName = "ranking_cavalry_archer.md"

// Ranking config (edit before running):
var (
	cavalryArcherLine = logic.Line{
		UnitIDs: []logic.UnitID{logic.CavalryArcher, logic.HeavyCavalryArcher},
		Class:   logic.ClassCavalryArcher,
	}
	// mountedCrossbowmanLine is in the extraLines, and has its own Castle Age baseline.
	mountedCrossbowmanLine = logic.Line{
		UnitIDs: []logic.UnitID{logic.MountedCrossbowman, logic.HeavyMountedCrossbowman},
		Class:   logic.ClassCavalryArcher,
	}
	// extraLines add a row for civilizations with a unit that plays like the cavalry archer line,
	// so they can have 2 rows, e.g. Mongols Heavy Cavalry Archer and Elite Mangudai.
	// Units of the Cavalry Archer class left out on purpose:
	//   - the Elephant Archer: too slow to kite.
	//   - the Genitour: it costs no gold and deals low damage, a trash unit.
	extraLines = []logic.Line{
		mountedCrossbowmanLine,
		{UnitIDs: []logic.UnitID{logic.Mangudai, logic.EliteMangudai}, Class: logic.ClassCavalryArcher},
		{UnitIDs: []logic.UnitID{logic.CamelArcher, logic.EliteCamelArcher}, Class: logic.ClassCavalryArcher},
		{UnitIDs: []logic.UnitID{logic.XianbeiRaider}, Class: logic.ClassCavalryArcher},
		{UnitIDs: []logic.UnitID{logic.Kipchak, logic.EliteKipchak}, Class: logic.ClassCavalryArcher},
		{UnitIDs: []logic.UnitID{logic.RathaRanged, logic.EliteRathaRanged}, Class: logic.ClassCavalryArcher},
		{UnitIDs: []logic.UnitID{logic.BolasRider, logic.EliteBolasRider}, Class: logic.ClassCavalryArcher},
		{UnitIDs: []logic.UnitID{logic.WarWagon, logic.EliteWarWagon}, Class: logic.ClassCavalryArcher},
		// the Conquistador keeps its own class, as its upgrades are the archer armors, Bloodlines and Husbandry only
		{UnitIDs: []logic.UnitID{logic.Conquistador, logic.EliteConquistador}, Class: logic.ClassConquistador},
		{UnitIDs: []logic.UnitID{logic.Arambai, logic.EliteArambai}, Class: logic.ClassConquistador},
		// the Mameluke and the Jarl are ranged cavalry with a melee attack:
		// the Forging line and the Barding line upgrade them, not the archer upgrades
		{UnitIDs: []logic.UnitID{logic.Mameluke, logic.EliteMameluke}, Class: logic.ClassCavalry},
		{UnitIDs: []logic.UnitID{logic.Jarl, logic.EliteJarl}, Class: logic.ClassCavalry},
	}

	// hussar is a fully upgraded Hussar, both the target of the cavalry archer and the attacker for its tank vs melee:
	// 95 HP, pierce armor 6, attack 7+4.
	hussar = tree.LoadUnitUpgraded(logic.Hussar)

	// halberdier is a fully upgraded Halberdier, speed 1.1 with Squires,
	// the counter that chases the cavalry archer, for its kite time.
	halberdier = tree.LoadUnitUpgraded(logic.Halberdier)
	// knight is a fully upgraded Knight, speed 1.485 with Husbandry, the most common chaser of cavalry archers,
	// a bit slower than a standard Heavy Cavalry Archer, so a slower unit cannot run away from it.
	knight = tree.LoadUnitUpgraded(logic.Knight)
	// eliteSkirmisher is a fully upgraded Elite Skirmisher, the main counter that cavalry archers face,
	// attack 7 pierce +4 vs Archers +2 vs Cavalry Archers, reload 3.
	eliteSkirmisher = tree.LoadUnitUpgraded(logic.EliteSkirmisher)

	// trebuchet and siegeRam are the siege that cavalry archers raid,
	// pierce armor 150 and 195, so every arrow does the minimum 1 damage plus the bonus attack.
	// The Siege Ram has armor 2 vs Rams, which cancels the Elite Bolas Rider +2 vs Rams.
	trebuchet = tree.LoadUnitUpgraded(logic.Trebuchet)
	siegeRam  = tree.LoadUnitUpgraded(logic.SiegeRam)
	// scorpion is the Castle Age Scorpion, the soft counter to cavalry archers behind the skirmishers,
	// 40 HP, pierce armor 7, so an arrow of attack 8 does only 1 damage and an arrow of attack 9 does 2.
	scorpion = tree.LoadUnitUpgraded(logic.Scorpion)

	// baseline is a standard fully upgraded Heavy Cavalry Archer, the 100% of each score weight:
	// attack 7+4, reload 1.8, range 7, speed 1.54, attack delay 0.9, 60 gold.
	baseline = logic.LoadRowStandard(tree, cavalryArcherLine)
	// castleAgeBaseline is the baseline as it is in the Castle Age, a standard Cavalry Archer
	// with the Castle Age upgrades (Bloodlines, Thumb Ring, Bodkin Arrow, Leather Archer Armor):
	// 70 HP, armor 2/2, range 6.
	castleAgeBaseline, _ = baseline.FindRowAtAge(logic.CastleAge)
	// castleAgeMountedCrossbowmanBaseline is the Castle Age baseline of the Mounted Crossbowman rows,
	// a standard Mounted Crossbowman with the Castle Age upgrades: 65 HP, armor 4/2, 65 gold.
	castleAgeMountedCrossbowmanBaseline, _ = logic.LoadRowStandard(tree, mountedCrossbowmanLine).FindRowAtAge(logic.CastleAge)

	// scoreWeights are the stats of the score, each weight is the score of that stat 100% better than the baseline.
	// A weight of 0 is 1 for the last stat and 4 times the next one for each stat above it.
	scoreWeights = []logic.WeightedCriterion{
		// Damage vs the Hussar, and per gold: the main job, killing the raiders that hunt cavalry archers,
		// per gold so a cheap weaker shot pays off, capped so a big bonus vs Cavalry does not decide alone,
		// e.g. the Xianbei Raider (35 gold), the Elite Mameluke +12 vs Cavalry at the cap.
		{Criterion: logic.NewCriterionDamagePerTwoSecondsVs(hussar), Weight: 1.6, Limit: 1},
		{Criterion: logic.NewCriterionDamagePerTwoSecondsPer100GoldVs(hussar), Weight: 2, Limit: 1},
		// Damage vs the baseline, small: the cavalry archer mirror mostly breaks ties,
		// with a higher cap so a unit built to beat cavalry archers still stands out,
		// e.g. the Elite Camel Archer +6 vs Cavalry Archers.
		{Criterion: logic.NewCriterionDamagePerTwoSecondsVs(baseline.Unit), Weight: 1, Limit: 1.2},
		// Damage vs the Elite Skirmisher, small: picking off the main counter when it gets close,
		// its pierce armor punishes weak arrows, capped so a melee hit does not decide alone,
		// e.g. the Elite Mangudai 5.6 vs the baseline 3.33, the Elite Bolas Rider 1.19, the Elite Jarl 11 at the cap.
		{Criterion: logic.NewCriterionDamagePerTwoSecondsVs(eliteSkirmisher), Weight: 0.2, Limit: 2},
		// Range: a tile less costs more than a tile more gains, as a shorter range has to walk in to fight,
		// capped so a very short range does not bury a strong unit,
		// e.g. the Magyars range 8 gains, the Elite Jarl range 5 loses in full, the Elite Mameluke range 3 at the cap.
		{Criterion: logic.CriterionRange, Weight: 10, WeightIfWorse: 15, Limit: 0.4},
		// Kite time vs the Halberdier: seconds per shot to stop, fire and win back the gap,
		// attack delay × speed / (speed - 1.1), capped so the slowest units do not lose without end,
		// e.g. the baseline 3.14 seconds, the Elite Mangudai 1.74, the Elite War Wagon 5.98.
		{Criterion: logic.NewCriterionKiteTimeVs(halberdier), Weight: 0.8, Limit: 1},
		// Speed deficit vs the Knight: how much slower than a Knight, which then forces the fight,
		// a straight line, and a unit faster than the Knight loses nothing,
		// e.g. the Elite Ratha (1.43) 0.055 slower, the Elite War Wagon (1.32) three times that.
		{Criterion: logic.NewCriterionSpeedDeficitVs(knight), Weight: 5},
		// Tank vs the baseline per cost: HP and pierce armor vs other archers, per cost as more units survive longer,
		// gold counts 3 times and food 1.5 times as much as wood; the cap keeps a huge tank from deciding alone,
		// e.g. the Turks +20 HP, the Huns (32w 48g), the Elite War Wagon (200 HP) at the cap.
		{Criterion: logic.NewCriterionTankPerCostVs(baseline.Unit, 1.5, 3), Weight: 1.5, Limit: 0.5},
		// Tank vs the Elite Skirmisher: HP and pierce armor vs the main counter, worse hurts a bit more than better helps,
		// with a high cap so the tanky units still rank among themselves,
		// e.g. the baseline 12 hits to die, the Tatars 14, the Elite Ratha 23, the Elite Jarl 53.
		{Criterion: logic.NewCriterionTankVs(eliteSkirmisher), Weight: 0.2, WeightIfWorse: 0.3, Limit: 1},
		// Tank vs the Hussar, small: HP and melee armor vs the raiders that hunt cavalry archers,
		// e.g. the baseline 14 hits to die, the Xianbei Raider (melee armor 8) 20 hits.
		{Criterion: logic.NewCriterionTankVs(hussar), Weight: 0.3, Limit: 0.5},
		// Wood and food cost, small and capped: the gold is already in the damage per gold,
		// and food counts more than wood, as the farms gather slower,
		// e.g. the Koreans Heavy Cavalry Archer (20w), the Elite Mameluke (55f).
		{Criterion: logic.NewCriterionWoodAndFoodCost(1.5), Weight: 0.1, Limit: 0.5},
		// Technology saving, small: free or cheaper upgrades break the ties of the combat,
		// e.g. the Tatars (Parthian Tactics and Thumb Ring free) vs the Turks (Chemistry free).
		{Criterion: logic.CriterionTechnologySaving, Weight: 0.1},
		// Thumb Ring, small: the stats leave out its accuracy, free helps from the first unit in the Castle Age,
		// and without it the line misses more at full range,
		// e.g. the Tatars free, the Khmer and the Goths without it.
		{Criterion: logic.NewCriterionFreeTechnology(logic.ThumbRing), Weight: 0.8},
		{Criterion: logic.NewCriterionMissingTechnology(logic.ThumbRing), Weight: 0.2},
		// Damage vs the Trebuchet and the Siege Ram, which cavalry archers raid: the minimum 1 damage per arrow
		// counts the arrows per second and the bonus attack, with a high cap so a big bonus stands out,
		// e.g. the Elite Mangudai +5 vs Siege Weapons, the Elite Kipchak several arrows each shot.
		{Criterion: logic.NewCriterionDamagePerTwoSecondsVs(trebuchet), Weight: 0.14, Limit: 5},
		{Criterion: logic.NewCriterionDamagePerTwoSecondsVs(siegeRam), Weight: 0.07, Limit: 5},
		// Castle Age score: a Castle Age upgrade missing or early counts again, as it lasts the whole age,
		// capped lower when better, as a strong Castle Age unit is replaced later; the Mounted Crossbowman vs its own standard,
		// e.g. Bloodlines missing, the Persians Parthian Tactics in the Castle Age.
		// Worse weighs more than better: a weak Castle Age unit is rarely made, so the line never gets its Imperial Age upgrades,
		// e.g. Bloodlines missing tells a Castle Age option from a mostly unusable line.
		{Criterion: newCriterionByMountedCrossbowman(
			logic.NewCriterionAtAge(logic.NewCriterionWeightedSum("Castle Age score", castleAgeBaseline, castleAgeScoreWeights), logic.CastleAge, -1),
			logic.NewCriterionAtAge(logic.NewCriterionWeightedSum("Castle Age score", castleAgeMountedCrossbowmanBaseline, castleAgeScoreWeights), logic.CastleAge, -1),
		), Weight: 1, WeightIfWorse: 2, Limit: 0.25, LimitIfWorse: 0.5},
		// Damage vs the Scorpion in the Castle Age, vs the standard Cavalry Archer for every row,
		// so the Mounted Crossbowman (attack 9, 2 damage per arrow) gains on the Cavalry Archer (attack 8, 1 damage).
		// It sits outside the Castle Age score, so its cap does not cancel it;
		// capped at the Mounted Crossbowman gain, so the strong Castle Age unique units, e.g. the Elite Mameluke melee attack,
		// gain no more than it.
		// A row without a Castle Age unit counts as the standard Cavalry Archer, as the Castle Age score already counts it.
		{Criterion: logic.NewCriterionAtAge(
			logic.NewCriterionDamagePerTwoSecondsVs(scorpion), logic.CastleAge,
			logic.NewCriterionDamagePerTwoSecondsVs(scorpion).Value(castleAgeBaseline),
		), Weight: 0.4, Limit: 0.6},
	}
	// castleAgeScoreWeights score the unit of the line in the Castle Age vs the castleAgeBaseline,
	// or vs the castleAgeMountedCrossbowmanBaseline for the Mounted Crossbowman,
	// by the tank per cost only, e.g. the Cavalry Archer without Bloodlines (50 HP), the Turks (90 HP), the Persians armor 3/4.
	// The damage is left out: its main Castle Age difference is Thumb Ring, which matters little that early,
	// and the Mounted Crossbowman is weaker vs cavalry archers but good vs the Scorpion, the Castle Age soft counter.
	castleAgeScoreWeights = []logic.WeightedCriterion{
		{Criterion: logic.NewCriterionTankPerCostVs(castleAgeBaseline.Unit, 1.5, 3), Weight: 2, Limit: 0.5},
	}

	// extraScores are the strengths the score leaves out.
	extraScores = map[logic.CivilizationID]float64{
		// the Ratha switches to a melee mode, to fight skirmishers, siege and buildings up close,
		// which no other cavalry archer can. It also makes up a bit for the tank cap,
		// as the Ratha needs 34 hits of the baseline to die, more than twice the baseline.
		// The Bengalis rank only the Ratha here, so the score of the civilization is the score of the Ratha.
		logic.Bengalis: 0.3,
		// the Archery Range works 10% faster, so the Heavy Mounted Crossbowman is trained faster
		logic.Britons: 0.05,
		// Steppe Husbandry: cavalry archers trained 100% faster,
		// but it is researched at the Castle, so it comes late and the faster training helps little
		logic.Cumans: 0.05,
		// regeneration 14 HP per minute, free from the civilization bonus,
		// heals the cavalry archers that survive between fights, as they rarely die in a fight they kite well;
		// and Aznauri Cavalry population space -20%, so a bigger army.
		logic.Georgians: 0.8,
		// the faster attack is free from the first cavalry archer,
		// while the Castle Age score leaves the damage out
		logic.Jurchens: 0.1,
		// the Heavy Cavalry Archer upgrade is available in the Castle Age
		logic.Khitans: 0.35,
		// trained 25% faster, so the army grows faster
		logic.Magyars: 0.2,
		// Parthian Tactics in the Castle Age: +1/+2 armor earlier, good for an all-in
		logic.Persians: 1.2,
		// +50% damage from higher elevation instead of the normal +25%,
		// and cavalry archers can usually choose to fight from a hill while running,
		// also +2 line of sight
		logic.Tatars: 0.5,
		// Conscription free, so the Archery Range works 33% faster early Imperial Age
		logic.Vietnamese: 0.02,
	}
	// unitExtraScores are the strengths the score leaves out that belong to one unit, not the whole civilization.
	unitExtraScores = map[logic.UnitID]float64{
		// the Conquistador skips the upgrades the standard Heavy Cavalry Archer needs,
		// as none of them changes it: Fletching, Bodkin Arrow, Bracer, Thumb Ring, Parthian Tactics, Chemistry,
		// about 2000 resources, which the technology saving leaves out as it counts only the cheaper upgrades.
		logic.EliteConquistador: 0.7,
		// similar upgrades cost saving as Conquistador
		logic.EliteArambai: 0.9,
		// the Bolas Rider skips most of the upgrades the standard Heavy Cavalry Archer needs,
		// e.g. Bloodlines, Thumb Ring, Parthian Tactics, Bracer, Husbandry, which the score counts as missing,
		// and its bolas slows the unit it hits, which the stats leave out
		logic.EliteBolasRider: 1.0,
	}

	// criteria sort the rows in order, the next one breaking ties of the previous.
	// The score decides, the others only break exact ties with what the score leaves out.
	// The cost is in the score through the damage per gold.
	criteria = []logic.Criterion{
		logic.NewCriterionWithUnitExtraScores(
			logic.NewCriterionWithExtraScores(logic.NewCriterionWeightedSum("Score", baseline, scoreWeights), extraScores),
			unitExtraScores,
		),
		// the strengths the score leaves out, roughly ordered:
		// the bonus attacks (vs Siege Weapons, Rams, Infantry),
		// then the handwritten traits (regeneration, bonus damage taken)
		logic.CriterionBonusAttackSum,
		logic.CriterionTraitWeightSum,
	}

	// bonusAttackColumnClasses are the bonus attacks that matter for a cavalry archer,
	// shown in their own column, so the note skips them:
	// vs the Hussar, vs the other cavalry archers,
	// a Heavy Cavalry Archer being both an archer and a cavalry archer,
	// and vs siege weapons and rams, which cavalry archers raid.
	bonusAttackColumnClasses = []logic.ArmorClassLabel{
		{Class: logic.ArmorClassCavalry, Label: "Cav"},
		{Class: logic.ArmorClassArchers, Label: "Archers"},
		{Class: logic.ArmorClassCavalryArchers, Label: "CavArcher"},
		{Class: logic.ArmorClassSiegeWeapons, Label: "Siege"},
		{Class: logic.ArmorClassRams, Label: "Ram"},
	}

	// columns of the output table, after the rank, civilization and unit,
	// apart from the criteria: a criterion sorts without a column of its own.
	columns = []logic.Column{
		// the score, 0 for the baseline, a standard fully upgraded unit
		logic.NewColumnFromCriterion(criteria[0]),
		// the basic stats, add the stats that matter for this line later
		// a range unit shows its offense first
		logic.ColumnRange,
		logic.ColumnAttack,
		logic.NewColumnBonusAttackShort(baseline, bonusAttackColumnClasses...),
		logic.ColumnReloadTime,
		// seconds from the start of the attack to the shot, lower is better
		logic.ColumnAttackDelay,
		logic.NewColumnFromCriterionNamed("DP2Svs Scout", logic.NewCriterionDamagePerTwoSecondsVs(hussar)),
		logic.ColumnHP,
		logic.ColumnMeleeArmor,
		logic.ColumnPierceArmor,
		// hits of the Elite Skirmisher to kill the unit, the main counter
		logic.NewColumnFromCriterionNamed("SkirmHits", logic.NewCriterionTankVs(eliteSkirmisher)),
		logic.ColumnCost,
		logic.ColumnSpeed,
		// the note skips the bonus attacks of the BonusATK column,
		// the bonus vs Spearmen, common to the line (Parthian Tactics),
		// and the Cranequins bonus vs Infantry, noted once under the table
		logic.NewColumnNoteSkippingBonusAttack(getSkippedBonusClasses),
	}
)

func main() {
	rows := logic.LoadRowsUpgraded(tree, cavalryArcherLine)
	for _, line := range extraLines {
		rows = append(rows, logic.LoadRowsUpgraded(tree, line)...)
	}
	logic.SortRows(rows, criteria)
	table := logic.RenderMarkdownTable(rows, columns) + formatCranequinsNote(rows)

	outputPath := filepath.Join(findSourceDir(), outputFileName)
	if err := os.WriteFile(outputPath, []byte(table), 0o644); err != nil {
		log.Fatalf("error os.WriteFile: %v", err)
	}
	log.Printf("wrote %v", outputPath)
}

// getSkippedBonusClasses are the bonus attacks left out of the note of a row.
func getSkippedBonusClasses(row logic.Row) []logic.ArmorClass {
	skipped := []logic.ArmorClass{logic.ArmorClassSpearmen}
	for _, label := range bonusAttackColumnClasses {
		skipped = append(skipped, label.Class)
	}
	if checkIsMountedCrossbowman(row.Unit.ID) {
		skipped = append(skipped, logic.ArmorClassInfantry)
	}
	return skipped
}

// formatCranequinsNote is the one line for the Cranequins bonus attack vs Infantry,
// instead of the same note on each Mounted Crossbowman row that has it.
func formatCranequinsNote(rows []logic.Row) string {
	var civilizations []string
	var amount float64
	for _, row := range rows {
		if bonus := row.Unit.Attacks[logic.ArmorClassInfantry]; checkIsMountedCrossbowman(row.Unit.ID) && bonus > 0 {
			civilizations = append(civilizations, row.Civilization)
			amount = bonus
		}
	}
	if len(civilizations) == 0 {
		return ""
	}
	slices.Sort(civilizations)
	return fmt.Sprintf("\nCranequins: Mounted Crossbowman bonus attack %v vs Infantry, for the %v.\n",
		amount, strings.Join(civilizations, ", "))
}

// checkIsMountedCrossbowman is true for both units of the Mounted Crossbowman line.
func checkIsMountedCrossbowman(id logic.UnitID) bool {
	return id == logic.MountedCrossbowman || id == logic.HeavyMountedCrossbowman
}

// newCriterionByMountedCrossbowman uses the mountedCrossbowman criterion for a Mounted Crossbowman row,
// and the criterion for the others, e.g. the Castle Age score vs the standard of each unit,
// so the Mounted Crossbowman loses for a missing upgrade, not for being a Mounted Crossbowman.
func newCriterionByMountedCrossbowman(criterion logic.Criterion, mountedCrossbowman logic.Criterion) logic.Criterion {
	return logic.Criterion{
		Name: criterion.Name,
		Value: func(row logic.Row) float64 {
			if checkIsMountedCrossbowman(row.Unit.ID) {
				return mountedCrossbowman.Value(row)
			}
			return criterion.Value(row)
		},
		IsHigherBetter: criterion.IsHigherBetter,
	}
}

// findSourceDir is the directory of this source file,
// so the output lands next to it whatever the working directory of "go run".
func findSourceDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Dir(file)
}

// tree is the embedded game data, parsed before the config that uses it,
// e.g. tree.LoadUnitUpgraded(logic.Hussar).
var tree = parseTechTreeOrExit()

// parseTechTreeOrExit parses the embedded game data, it exits on error.
func parseTechTreeOrExit() *logic.TechTree {
	tree, err := logic.ParseTechTree(data.Civilizations, data.Units, data.Technologies, logic.ParseGameStrings(data.GameStringsEnglish))
	if err != nil {
		log.Fatalf("error logic.ParseTechTree: %v", err)
	}
	return tree
}
