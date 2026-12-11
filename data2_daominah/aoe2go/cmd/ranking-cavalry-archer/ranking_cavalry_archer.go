// Command ranking-cavalry-archer writes the AoE2 DE civilizations ranked by their fully upgraded cavalry archer line unit,
// as a Markdown table next to its source file, one row per civilization, plus extra rows for unique cavalry archers.
package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"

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
	// extraLines add a row for civilizations with a unit that plays like the cavalry archer line,
	// so they can have 2 rows, e.g. Mongols Heavy Cavalry Archer and Elite Mangudai.
	// Units of the Cavalry Archer class left out on purpose:
	//   - the Elephant Archer: too slow to kite.
	//   - the Genitour: it costs no gold and deals low damage, a trash unit.
	extraLines = []logic.Line{
		{UnitIDs: []logic.UnitID{logic.MountedCrossbowman, logic.HeavyMountedCrossbowman}, Class: logic.ClassCavalryArcher},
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

	// baseline is a standard fully upgraded Heavy Cavalry Archer, the 100% of each score weight:
	// attack 7+4, reload 1.8, range 7, speed 1.54, attack delay 0.9, 60 gold.
	baseline = logic.NewRowFromUnit(tree.LoadUnitUpgraded(logic.HeavyCavalryArcher))

	// scoreWeights are the stats of the score, each weight is the score of that stat 100% better than the baseline.
	// A weight of 0 is 1 for the last stat and 4 times the next one for each stat above it.
	//   - Damage vs the Hussar, and per gold: the main job, killing the raiders that hunt cavalry archers,
	//     so a cheap unit with a weaker shot can still pay off, e.g. the Xianbei Raider (35 gold).
	//     The cap keeps a big bonus vs Cavalry from deciding alone,
	//     e.g. the Elite Mameluke +12 vs Cavalry, a melee attack 4 times the baseline damage with range 3,
	//     while the best real cavalry archer stays below it, e.g. the Elite Conquistador.
	//   - Range: a tile less costs more than a tile more gains, as a shorter range has to walk into the others to fight,
	//     e.g. the Magyars range 8 gains, the Elite Kipchak range 6 loses more, despite its cheap gold and its speed.
	//     Range 8 makes up for most of the slowness of the Heavy Mounted Crossbowman, e.g. the Danes and the Saxons.
	//     The cap keeps a very short range from burying a strong unit, e.g. the Elite Mameluke range 3,
	//     while the range 5 units lose in full, e.g. the Elite Jarl, the Elite Arambai.
	//   - Kite time vs the Halberdier: the seconds per shot to stop for the attack delay, fire,
	//     and win back the gap on its counter, attack delay × speed / (speed - 1.1), 3.14 seconds for the baseline.
	//     It combines the attack delay and the speed, e.g. the Elite Mangudai (delay 0.5) 1.74 seconds,
	//     the Elite Ratha (delay 0.62, speed 1.43) 2.69 seconds, its short delay makes up for its speed.
	//     A speed near the Halberdier hurts a lot, e.g. the Elite War Wagon (delay 1, speed 1.32) 5.98 seconds.
	//     The cap keeps the slowest units from losing without end at the bottom,
	//     e.g. the Castle Age Mounted Crossbowman (speed 1.25) 7.58 seconds.
	//   - Speed deficit vs the Knight: how much slower than a Knight, which then forces the fight,
	//     a straight line so a bit slower loses a little, much slower a lot,
	//     e.g. the Elite Ratha (1.43) 0.055 slower, a melee tank that rarely needs to run,
	//     the Elite War Wagon (1.32) 0.165 slower, three times the Ratha.
	//     A unit faster than the Knight loses nothing, e.g. the Elite Bolas Rider (1.5).
	//   - Damage vs the baseline, small on purpose: the cavalry archer mirror mostly breaks ties,
	//     e.g. the Japanese +2 vs Archers.
	//     The cap is higher than the damage vs the Hussar, so a unit built to beat cavalry archers still stands out,
	//     e.g. the Elite Camel Archer +6 vs Cavalry Archers, the Elite Mameluke +12 vs Cavalry,
	//     while a strong all-round shot does not, e.g. the Elite Jarl.
	//   - Tank vs the baseline: HP and pierce armor together, vs other archers,
	//     e.g. the Tatars +1 pierce armor, the Turks +20 HP, the Khitans without Bloodlines (60 HP).
	//     It is weighted so a tanky Heavy Cavalry Archer beats a cheap fragile unit,
	//     e.g. the Turks (20 hits to kill) above the Elite Bolas Rider (13 hits).
	//     The cap keeps a huge tank from deciding alone, as nobody fights it with cavalry archers,
	//     e.g. the Elite War Wagon (200 HP).
	//   - Tank vs the Hussar, small: HP and melee armor vs the raiders that hunt cavalry archers,
	//     the baseline needs 14 hits to die, e.g. the Xianbei Raider (melee armor 8) 20 hits, the Elite War Wagon 25 hits.
	//   - Tank vs the Elite Skirmisher: HP and pierce armor vs the main counter,
	//     the baseline needs 12 hits to die, e.g. the Tatars 14 hits, without Parthian Tactics 9 hits,
	//     the Bohemians Mounted Crossbowman 5 hits.
	//     Being worse hurts a bit more than being better helps, but both stay small, as the other tank stats count it too.
	//     The cap is high so the tanky units still rank among themselves, e.g. the Elite Ratha 23 hits, the Elite Mameluke 20 hits,
	//     yet a unit outside the Archers class cannot decide alone, as the Skirmisher bonus attack misses it,
	//     e.g. the Elite Jarl 53 hits.
	//   - Wood and food cost, small and capped: the gold is already in the damage per gold,
	//     and cheap wood helps a little only, e.g. the Koreans Heavy Cavalry Archer (20w).
	//     Food counts more than wood, as the farms gather slower,
	//     so a unit paying food is not free of the other resources, e.g. the Elite Mameluke (55f), the Elite Jarl (75f).
	//     The cap keeps a small base of wood from swinging the score, e.g. the Elite War Wagon (100w).
	//   - Technology saving, small: free or cheaper upgrades break the ties of the combat,
	//     e.g. the Tatars (Parthian Tactics and Thumb Ring free) vs the Turks (Chemistry free),
	//     as the two tie head to head: 20 hits each, Sipahi HP vs Silk Armor.
	//   - Thumb Ring, small: the stats leave out its accuracy, as the miss chance depends on the distance,
	//     a close target gets hit most of the time even without it.
	//     Free Thumb Ring helps, as cavalry archers hit well from the first one in the Castle Age, e.g. the Tatars.
	//     Without Thumb Ring the line misses more at full range, e.g. the Khmer, the Goths, the Mounted Crossbowman of the Vikings.
	//   - Damage vs the Trebuchet and vs the Siege Ram, the Trebuchet more as the more common raid target:
	//     the minimum 1 damage per arrow counts the arrows per second and the bonus attack,
	//     e.g. the Elite Mangudai +5 vs Siege Weapons, the Elite Kipchak several arrows each shot,
	//     the Xianbei Raider charged volley of 6 arrows every 30 seconds, the Heavy Mounted Crossbowman reload 2.25.
	//     The cap is high so a big bonus vs Siege Weapons stands out from several arrows.
	scoreWeights = []logic.WeightedCriterion{
		{Criterion: logic.NewCriterionDamagePerTwoSecondsVs(hussar), Weight: 1.6, Limit: 1},
		{Criterion: logic.NewCriterionDamagePerTwoSecondsPer100GoldVs(hussar), Weight: 2, Limit: 1},
		{Criterion: logic.NewCriterionDamagePerTwoSecondsVs(baseline.Unit), Weight: 1, Limit: 2},
		{Criterion: logic.CriterionRange, Weight: 10, WeightIfWorse: 15, Limit: 0.4},
		{Criterion: logic.NewCriterionKiteTimeVs(halberdier), Weight: 1, Limit: 1},
		{Criterion: logic.NewCriterionSpeedDeficitVs(knight), Weight: 5},
		{Criterion: logic.NewCriterionTankVs(baseline.Unit), Weight: 1.5, Limit: 0.5},
		{Criterion: logic.NewCriterionTankVs(eliteSkirmisher), Weight: 0.2, WeightIfWorse: 0.3, Limit: 1},
		{Criterion: logic.NewCriterionTankVs(hussar), Weight: 0.3, Limit: 0.5},
		{Criterion: logic.NewCriterionWoodAndFoodCost(1.5), Weight: 0.1, Limit: 0.5},
		{Criterion: logic.CriterionTechnologySaving, Weight: 0.1},
		{Criterion: logic.NewCriterionFreeTechnology(logic.ThumbRing), Weight: 0.8},
		{Criterion: logic.NewCriterionMissingTechnology(logic.ThumbRing), Weight: 0.3},
		{Criterion: logic.NewCriterionDamagePerTwoSecondsVs(trebuchet), Weight: 0.1, Limit: 5},
		{Criterion: logic.NewCriterionDamagePerTwoSecondsVs(siegeRam), Weight: 0.05, Limit: 5},
	}

	// extraScores are the strengths the score leaves out.
	extraScores = map[logic.CivilizationID]float64{
		// the Ratha switches to a melee mode, to fight skirmishers, siege and buildings up close,
		// which no other cavalry archer can. It also makes up a bit for the tank cap,
		// as the Ratha needs 34 hits of the baseline to die, more than twice the baseline.
		// The Bengalis rank only the Ratha here, so the score of the civilization is the score of the Ratha.
		logic.Bengalis: 0.3,
		// +50% damage from higher elevation instead of the normal +25%,
		// and a cavalry archer is fast enough to pick the high ground for its fights;
		// and +2 line of sight, to spot the enemy army first while kiting.
		logic.Tatars: 0.4,
		// trained 25% faster, so the army grows faster
		logic.Magyars: 0.3,
		// the Archery Range works 10% faster, so the Heavy Mounted Crossbowman is trained faster
		logic.Britons: 0.05,
		// Conscription free, so the Archery Range works 33% faster early Imperial Age
		logic.Vietnamese: 0.02,
		// regeneration 14 HP per minute, free from the civilization bonus,
		// heals the cavalry archers that survive between fights, as they rarely die in a fight they kite well;
		// and Aznauri Cavalry population space -20%, so a bigger army.
		logic.Georgians: 0.6,
		// the Heavy Cavalry Archer upgrade is available in the Castle Age
		logic.Khitans: 0.1,
		// Parthian Tactics is available in the Castle Age, +1 melee and +2 pierce armor earlier
		logic.Persians: 0.2,
	}
	// unitExtraScores are the strengths the score leaves out that belong to one unit, not the whole civilization.
	unitExtraScores = map[logic.UnitID]float64{
		// the Conquistador skips the upgrades the standard Heavy Cavalry Archer needs,
		// as none of them changes it: Fletching, Bodkin Arrow, Bracer, Thumb Ring, Parthian Tactics, Chemistry,
		// about 2000 resources, which the technology saving leaves out as it counts only the cheaper upgrades.
		logic.EliteConquistador: 0.2,
		// similar upgrades cost saving as Conquistador
		logic.EliteArambai: 0.2,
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

	// columns of the output table, after the rank, civilization and unit,
	// apart from the criteria: a criterion sorts without a column of its own.
	columns = []logic.Column{
		// the score, 0 for the baseline, a standard fully upgraded unit
		logic.NewColumnFromCriterion(criteria[0]),
		// the basic stats, add the stats that matter for this line later
		// a range unit shows its offense first
		logic.ColumnRange,
		logic.ColumnAttack,
		// the bonus attacks that matter for a cavalry archer: vs the Hussar, vs the other cavalry archers,
		// a Heavy Cavalry Archer being both an archer and a cavalry archer,
		// and vs siege weapons and rams, which cavalry archers raid
		logic.NewColumnBonusAttackShort(baseline,
			logic.ArmorClassLabel{Class: logic.ArmorClassCavalry, Label: "Cav"},
			logic.ArmorClassLabel{Class: logic.ArmorClassArchers, Label: "Archers"},
			logic.ArmorClassLabel{Class: logic.ArmorClassCavalryArchers, Label: "CavArcher"},
			logic.ArmorClassLabel{Class: logic.ArmorClassSiegeWeapons, Label: "Siege"},
			logic.ArmorClassLabel{Class: logic.ArmorClassRams, Label: "Ram"},
		),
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
		// the bonus attack vs Spearmen is common to the line (Parthian Tactics), so it is not noted
		logic.NewColumnNoteWithBonusAttack(logic.ArmorClassSpearmen),
	}
)

func main() {
	rows := logic.LoadRowsUpgraded(tree, cavalryArcherLine)
	for _, line := range extraLines {
		rows = append(rows, logic.LoadRowsUpgraded(tree, line)...)
	}
	logic.SortRows(rows, criteria)
	table := logic.RenderMarkdownTable(rows, columns)

	outputPath := filepath.Join(findSourceDir(), outputFileName)
	if err := os.WriteFile(outputPath, []byte(table), 0o644); err != nil {
		log.Fatalf("error os.WriteFile: %v", err)
	}
	log.Printf("wrote %v", outputPath)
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
