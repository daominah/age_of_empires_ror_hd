package logic

import (
	"math"
	"reflect"
	"slices"
)

// Criterion sorts the rows, in the configured order.
type Criterion struct {
	Name           string
	Value          func(row Row) float64
	IsHigherBetter bool
}

// NewColumnFromCriterion shows the value of a criterion, e.g. the tank vs a Castle.
func NewColumnFromCriterion(criterion Criterion) Column {
	return Column{Name: criterion.Name, Value: func(row Row) string { return formatNumber(criterion.Value(row)) }}
}

// NewColumnFromCriterionNamed is NewColumnFromCriterion with a shorter name for the header,
// e.g. "DP2Svs Scout" for the damage vs a fully upgraded Hussar.
func NewColumnFromCriterionNamed(name string, criterion Criterion) Column {
	column := NewColumnFromCriterion(criterion)
	column.Name = name
	return column
}

// Criteria on the unit stats, lower is better for cost and reload time.
var (
	CriterionCost = Criterion{Name: "Cost", Value: func(r Row) float64 { return r.Unit.Cost.Sum() }}
	// CriterionCostBeforeUniqueTechnologies ranks a cost saving from a unique technology
	// below the same cost for free, e.g. Magyars and Berbers above Gurjaras (Kshatriyas).
	CriterionCostBeforeUniqueTechnologies = Criterion{
		Name:  "Cost before unique tech",
		Value: func(r Row) float64 { return r.UnitWithoutUniqueTechnologies.Cost.Sum() },
	}
	// CriterionFoodCost is the food alone, for a line where the food is the scarce resource, e.g. the skirmisher.
	CriterionFoodCost   = Criterion{Name: "Food cost", Value: func(r Row) float64 { return r.Unit.Cost.Food }}
	CriterionAttack     = Criterion{Name: "Attack", Value: func(r Row) float64 { return getAttack(r.Unit) }, IsHigherBetter: true}
	CriterionReloadTime = Criterion{Name: "Reload time", Value: func(r Row) float64 { return r.Unit.ReloadTime }}
	CriterionRange      = Criterion{Name: "Range", Value: func(r Row) float64 { return r.Unit.Range }, IsHigherBetter: true}
	CriterionSpeed      = Criterion{Name: "Speed", Value: func(r Row) float64 { return r.Unit.Speed }, IsHigherBetter: true}
)

// NewCriterionKiteTimeVs is the seconds the row unit takes for each shot while it kites the chaser, less is better:
// it stands still for its attack delay while the chaser closes in,
// then it runs to win back that gap, so attack delay × speed / (speed - chaser speed),
// e.g. a Heavy Cavalry Archer (delay 0.9, speed 1.54) vs a Halberdier (speed 1.1) 3.14 seconds,
// the Elite Mangudai (delay 0.5) 1.74 seconds.
// It combines the attack delay and the speed: a short attack delay makes up for a bit less speed,
// and a speed near the chaser speed hurts a lot, as the gap takes ever longer to win back.
// A unit not faster than the chaser never wins back the gap: infinite seconds, so use it with a Limit.
func NewCriterionKiteTimeVs(chaser Unit) Criterion {
	return Criterion{
		Name: "Kite time vs " + chaser.Name,
		Value: func(r Row) float64 {
			margin := r.Unit.Speed - chaser.Speed
			if margin <= 0 {
				return math.Inf(1)
			}
			return r.Unit.AttackDelay * r.Unit.Speed / margin
		},
	}
}

// NewCriterionSpeedDeficitVs is how much slower the row unit is than the chaser, less is better,
// 0 for a unit at least as fast, which can always run away,
// e.g. vs a Knight (1.485 with Husbandry): the Elite Ratha (1.43) 0.055, the Elite War Wagon (1.32) 0.165.
// A slower unit cannot run away, and the more it lacks, the sooner the chaser forces it to fight,
// so its baseline is 0 for a cavalry archer, and a score counts the deficit itself, not a ratio.
func NewCriterionSpeedDeficitVs(chaser Unit) Criterion {
	return Criterion{
		Name:  "Speed deficit vs " + chaser.Name,
		Value: func(r Row) float64 { return math.Max(0, chaser.Speed-r.Unit.Speed) },
	}
}

// NewCriterionWoodAndFoodCost is the wood plus the food times foodRate, less is better,
// for a line whose gold is already in the score, e.g. the cavalry archer,
// so a unit that pays food instead of wood does not count as free of both,
// e.g. the Elite Mameluke 55f, with the food rate above 1 as the farms gather slower than the lumberjacks.
func NewCriterionWoodAndFoodCost(foodRate float64) Criterion {
	return Criterion{
		Name:  "Wood and food cost",
		Value: func(r Row) float64 { return r.Unit.Cost.Wood + r.Unit.Cost.Food*foodRate },
	}
}

// NewCriterionTankVs is the whole hits of the attacker to kill the row unit, more is better,
// as in the game: a few HP or armor that do not save a hit do not count.
// It combines the HP and the armor, e.g. Bloodlines +20 HP and Parthian Tactics +2 pierce armor.
func NewCriterionTankVs(attacker Unit) Criterion {
	return Criterion{
		Name:           "Tank vs " + attacker.Name,
		Value:          func(r Row) float64 { return float64(CalculateHitsToKill(attacker, r.Unit)) },
		IsHigherBetter: true,
	}
}

// NewCriterionTankPerCostVs is NewCriterionTankVs per 100 resources of the row unit cost,
// with food and gold weighted as they are harder to gather than wood,
// so a cheaper unit survives more per resource spent,
// e.g. the Huns Heavy Cavalry Archer (32w 48g).
func NewCriterionTankPerCostVs(attacker Unit, foodRate float64, goldRate float64) Criterion {
	return Criterion{
		Name: "Tank vs " + attacker.Name + " per cost",
		Value: func(r Row) float64 {
			cost := r.Unit.Cost.Wood + r.Unit.Cost.Food*foodRate + r.Unit.Cost.Gold*goldRate
			// a unit without cost counts as 1 resource
			return float64(CalculateHitsToKill(attacker, r.Unit)) * 100 / math.Max(1, cost)
		},
		IsHigherBetter: true,
	}
}

// NewCriterionTankVsBeforeUniqueTechnologies is NewCriterionTankVs on the unit without its unique technologies,
// to rank a strength from a unique technology below the same strength for free,
// e.g. Turks above Tatars (Silk Armor).
func NewCriterionTankVsBeforeUniqueTechnologies(attacker Unit) Criterion {
	return Criterion{
		Name:           "Tank vs " + attacker.Name + " before unique tech",
		Value:          func(r Row) float64 { return float64(CalculateHitsToKill(attacker, r.UnitWithoutUniqueTechnologies)) },
		IsHigherBetter: true,
	}
}

// NewCriterionHitsToKillTarget is the hits of the row unit to kill the target, fewer is better,
// e.g. a skirmisher shooting an Arbalester.
func NewCriterionHitsToKillTarget(target Unit) Criterion {
	return Criterion{
		Name: "Hits to kill " + target.Name,
		Value: func(r Row) float64 {
			return float64(CalculateHitsToKill(r.Unit, target))
		},
	}
}

// NewCriterionBonusAttackVs is the bonus attack of the row unit against the armor class, more is better,
// e.g. the Saracens Elite Skirmisher +3 vs Standard Buildings.
func NewCriterionBonusAttackVs(class ArmorClass) Criterion {
	return Criterion{
		Name:           "Bonus attack vs " + class.String(),
		Value:          func(r Row) float64 { return r.Unit.Attacks[class] },
		IsHigherBetter: true,
	}
}

// CriterionBonusAttackSum is the sum of the bonus attacks of the row unit, all classes but melee and pierce,
// more is better, a rough tie-breaker, e.g. the Mongols Elite Mangudai +5 vs Siege Weapons.
var CriterionBonusAttackSum = NewCriterionBonusAttackSumExcept()

// NewCriterionBonusAttackSumExcept is CriterionBonusAttackSum without the bonus attacks against commonClasses,
// the classes the whole line has a bonus against, so a standard unit sums 0
// and only the bonus attacks of a civilization count, e.g. the Lithuanians Winged Hussar +4 vs Gunpowder Units.
func NewCriterionBonusAttackSumExcept(commonClasses ...ArmorClass) Criterion {
	return Criterion{
		Name: "Bonus attack sum",
		Value: func(r Row) float64 {
			sum := 0.0
			for class, amount := range r.Unit.Attacks {
				if class != ArmorClassMelee && class != ArmorClassPierce && !slices.Contains(commonClasses, class) {
					sum += amount
				}
			}
			return sum
		},
		IsHigherBetter: true,
	}
}

// CriterionTraitWeightSum is the sum of the weights of the handwritten traits of the row unit, more is better,
// a rough tie-breaker as every trait is a strength, e.g. the Sicilians bonus damage taken -40%.
var CriterionTraitWeightSum = Criterion{
	Name: "Trait weight sum",
	Value: func(r Row) float64 {
		sum := 0.0
		for _, trait := range Traits {
			if trait.CivilizationID == r.CivilizationID && trait.CheckHasUnit(r.Unit.ID) {
				sum += trait.Weight
			}
		}
		return sum
	},
	IsHigherBetter: true,
}

// CriterionHasCheaperTechnologies is 1 if the civilization researches some upgrades of the row unit cheaper,
// more is better, a rough tie-breaker that leaves out how much cheaper, e.g. the Spanish Blacksmith without gold.
var CriterionHasCheaperTechnologies = Criterion{
	Name: "Has cheaper technologies",
	Value: func(r Row) float64 {
		if FormatTechnologyCostNote(r) == "" {
			return 0
		}
		return 1
	},
	IsHigherBetter: true,
}

// CriterionTechnologySaving is the resources the civilization saves on the upgrades of the row unit, more is better,
// e.g. the Tatars cavalry archer above the Turks one, Parthian Tactics and Thumb Ring free vs Chemistry free.
// It counts in 1000 resources:
// in a score, its baseline is 0, so its weight is the score of 1000 resources saved.
var CriterionTechnologySaving = Criterion{
	Name:           "Technology saving",
	Value:          func(r Row) float64 { return CalculateTechnologySaving(r) / 1000 },
	IsHigherBetter: true,
}

// NewCriterionMissingTechnology is 1 if the civilization lacks the technology, 0 if it researches it, less is better,
// for a strength of the technology the stats leave out,
// e.g. the Thumb Ring accuracy, which the effects do not model.
// The baseline has the technology, so a civilization with it scores 0 and only a missing one loses score.
// A unit the technology does not change misses nothing, e.g. the Varangians Elite Jarl without Thumb Ring.
func NewCriterionMissingTechnology(id TechID) Criterion {
	return Criterion{
		Name: "Missing " + TechnologyEffects[id].Name,
		Value: func(r Row) float64 {
			if checkHasTechnology(r, id) {
				return 0
			}
			upgraded := r.Unit.clone()
			TechnologyEffects[id].Apply(&upgraded)
			if reflect.DeepEqual(upgraded, r.Unit) {
				return 0
			}
			return 1
		},
		IsHigherBetter: false,
	}
}

// checkHasTechnology returns whether the row's civilization researches the technology,
// even one that leaves the unit's stats unchanged.
// A row without steps is the standard fully upgraded unit, e.g. the baseline, so it has every technology.
func checkHasTechnology(r Row, id TechID) bool {
	if len(r.Steps) == 0 {
		return true
	}
	for _, step := range r.Steps {
		if step.Technology.ID == id {
			return true
		}
	}
	return false
}

// NewCriterionFreeTechnology is 1 if the civilization gets the technology for free, 0 if not, more is better,
// for a free technology worth more than the resources it saves,
// e.g. the Tatars Thumb Ring, accurate cavalry archers from the first one in the Castle Age.
func NewCriterionFreeTechnology(id TechID) Criterion {
	return Criterion{
		Name: "Free " + TechnologyEffects[id].Name,
		Value: func(r Row) float64 {
			if !checkHasTechnology(r, id) {
				return 0
			}
			for _, change := range TechnologyCostChanges {
				if change.CivilizationID == r.CivilizationID && change.Resource == AllResources &&
					change.Multiplier == 0 && containsTechID(change.TechnologyIDs, id) {
					return 1
				}
			}
			return 0
		},
		IsHigherBetter: true,
	}
}

// NewCriterionDamagePerThreeSecondsVs is NewCriterionDamagePerTwoSecondsVs in 3 seconds,
// for a line that reloads in 3 seconds, so the value is the damage of one shot, e.g. a skirmisher.
func NewCriterionDamagePerThreeSecondsVs(target Unit) Criterion {
	return Criterion{
		// DP3S is short for damage per 3 seconds, the column reads e.g. "DP3SvsArbalester"
		Name:           "DP3Svs " + target.Name,
		Value:          func(r Row) float64 { return CalculateDamagePerTwoSeconds(r.Unit, target) * 3 / 2 },
		IsHigherBetter: true,
	}
}

// NewCriterionDamagePerTwoSecondsVs is the damage of the row unit on the target in 2 seconds, more is better,
// e.g. a Hussar vs an Arbalester. Unlike the attack, it includes the reload time, the armor of the target,
// the extra arrows and the charged attack.
func NewCriterionDamagePerTwoSecondsVs(target Unit) Criterion {
	return Criterion{
		// DP2S is short for damage per 2 seconds, the column reads e.g. "DP2SvsHussar"
		Name:           "DP2Svs " + target.Name,
		Value:          func(r Row) float64 { return CalculateDamagePerTwoSeconds(r.Unit, target) },
		IsHigherBetter: true,
	}
}

// NewCriterionDamagePerTwoSecondsPer100GoldVs is NewCriterionDamagePerTwoSecondsVs per 100 gold of the row unit cost,
// more is better, e.g. the Xianbei Raider 35 gold.
// Per 100 gold keeps it on the scale of the damage.
func NewCriterionDamagePerTwoSecondsPer100GoldVs(target Unit) Criterion {
	return Criterion{
		Name: "DP2Svs " + target.Name + " per 100 gold",
		Value: func(r Row) float64 {
			// a unit without gold counts as 1 gold
			return CalculateDamagePerTwoSeconds(r.Unit, target) * 100 / math.Max(1, r.Unit.Cost.Gold)
		},
		IsHigherBetter: true,
	}
}

// NewCriterionDiscountUniqueTechnologies counts only a share of what the unique technologies add to the criterion,
// as a stat locked behind a unique technology is a downside: it costs a Castle and a lot of resources,
// e.g. 0.75 counts 3/4 of the Aztecs Atlatl +1 attack +1 range.
func NewCriterionDiscountUniqueTechnologies(criterion Criterion, uniqueTechnologyShare float64) Criterion {
	return Criterion{
		Name: criterion.Name,
		Value: func(r Row) float64 {
			rowWithoutUniqueTechnologies := r
			rowWithoutUniqueTechnologies.Unit = r.UnitWithoutUniqueTechnologies
			without := criterion.Value(rowWithoutUniqueTechnologies)
			return without + uniqueTechnologyShare*(criterion.Value(r)-without)
		},
		IsHigherBetter: criterion.IsHigherBetter,
	}
}

// NewCriterionWithExtraScores adds a handwritten score to the criterion for some civilizations,
// for a strength the stats leave out, e.g. the Koreans free archer armors.
func NewCriterionWithExtraScores(criterion Criterion, extraScores map[CivilizationID]float64) Criterion {
	return Criterion{
		Name:           criterion.Name,
		Value:          func(r Row) float64 { return criterion.Value(r) + extraScores[r.CivilizationID] },
		IsHigherBetter: criterion.IsHigherBetter,
	}
}

// NewCriterionWithUnitExtraScores adds a handwritten score to the criterion for some units,
// for a civilization with several rows where the strength belongs to one unit only,
// e.g. the Spanish Elite Conquistador, not their Heavy Mounted Crossbowman.
func NewCriterionWithUnitExtraScores(criterion Criterion, extraScores map[UnitID]float64) Criterion {
	return Criterion{
		Name:           criterion.Name,
		Value:          func(r Row) float64 { return criterion.Value(r) + extraScores[r.Unit.ID] },
		IsHigherBetter: criterion.IsHigherBetter,
	}
}

// NewCriterionAtAge is the criterion of the row as the civilization plays it in the age, see Row.FindRowAtAge,
// so a technology of an earlier age counts for the whole age it is missing or available early,
// e.g. Bloodlines missing for the whole Castle Age, Persians Parthian Tactics in the Castle Age.
// A row not available in the age yet gets the unavailableValue.
func NewCriterionAtAge(criterion Criterion, age TechID, unavailableValue float64) Criterion {
	return Criterion{
		Name: criterion.Name + " in the " + AgeNames[age],
		Value: func(r Row) float64 {
			rowAtAge, isAvailable := r.FindRowAtAge(age)
			if !isAvailable {
				return unavailableValue
			}
			return criterion.Value(rowAtAge)
		},
		IsHigherBetter: criterion.IsHigherBetter,
	}
}

// WeightedCriterion is a criterion in a NewCriterionWeightedSum.
type WeightedCriterion struct {
	Criterion Criterion
	// Weight is the score of the criterion value 100% better than the baseline,
	// e.g. with a weight of 1, a value 10% better adds 0.1.
	// 0 is the default: 1 for the last criterion, 4 times the next one for each criterion above it,
	// so a criterion added without tuning ranks by its place in the list.
	Weight float64
	// WeightIfWorse replaces the Weight when the row is worse than the baseline, 0 to keep the Weight,
	// e.g. a range of 6 hurts a cavalry archer more than a range of 8 helps it.
	WeightIfWorse float64
	// Limit caps how much better or worse than the baseline the criterion counts, 0 for no cap,
	// e.g. 0.5 counts anything more than 50% better as 50% better,
	// so one stat far from the baseline does not decide the rank alone, e.g. the Elite War Wagon tank.
	Limit float64
	// LimitIfWorse replaces the Limit when the row is worse than the baseline, 0 to keep the Limit,
	// e.g. a missing Castle Age upgrade hurts the whole age, while a strong Castle Age unit is replaced later.
	LimitIfWorse float64
}

// NewCriterionWeightedSum is the sum of the criteria values compared to the baseline row, more is better.
// Each value is how much better the row is than the baseline, e.g. +14% for a range of 8 vs 7,
// -14% for a reload time of 2 vs 1.75 as lower is better, times its weight.
// Comparing to a baseline puts all the criteria on the same scale, whatever their unit,
// e.g. a standard fully upgraded Heavy Cavalry Archer for the cavalry archer line.
// A criterion of 0 for the baseline counts its difference instead, as no ratio exists.
func NewCriterionWeightedSum(name string, baseline Row, terms []WeightedCriterion) Criterion {
	weights := make([]float64, len(terms))
	defaultWeight := 1.0
	for i := len(terms) - 1; i >= 0; i-- {
		weights[i] = terms[i].Weight
		if weights[i] == 0 {
			weights[i] = defaultWeight
		}
		defaultWeight *= 4
	}
	return Criterion{
		Name: name,
		Value: func(r Row) float64 {
			score := 0.0
			for i, term := range terms {
				value, reference := term.Criterion.Value(r), term.Criterion.Value(baseline)
				better := value - reference
				if reference != 0 {
					better = better / math.Abs(reference)
				}
				if !term.Criterion.IsHigherBetter {
					better = -better
				}
				if term.Limit > 0 {
					better = math.Min(term.Limit, better)
				}
				limitIfWorse := term.Limit
				if term.LimitIfWorse > 0 {
					limitIfWorse = term.LimitIfWorse
				}
				if limitIfWorse > 0 {
					better = math.Max(-limitIfWorse, better)
				}
				weight := weights[i]
				if better < 0 && term.WeightIfWorse != 0 {
					weight = term.WeightIfWorse
				}
				score += weight * better
			}
			return score
		},
		IsHigherBetter: true,
	}
}
