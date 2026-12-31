package items

import (
	"strings"

	"github.com/GoMudEngine/GoMud/internal/casing"
)

// materialLeadingPrefixes lists lowercase leading articles and quality
// adjectives stripped by MaterialRootName.
var materialLeadingPrefixes = []string{
	"a ",
	"an ",
	"poor ",
	"fine ",
	"standard ",
}

// materialFormSuffixes lists lowercase trailing material-form nouns stripped
// by MaterialRootName.
var materialFormSuffixes = []string{
	" ingot",
	" bar",
	" ore",
	" plank",
	" timber",
	" strip",
	" hide",
	" pelt",
	" cloth",
	" thread",
	" spool",
	" dust",
	" shaving",
	" nodule",
	" vial",
	" flask",
}

// MaterialRootName strips leading articles ("a ", "an "), leading quality
// prefixes ("poor ", "fine ", "standard "), and trailing material-form suffixes
// (" ingot", " bar", " ore", " plank", " timber", " strip", " hide", " pelt",
// " cloth", " thread", " spool", " dust", " shaving", " nodule", " vial",
// " flask") case-insensitively and returns the Title-cased root material name.
func MaterialRootName(rawName string) string {
	s := strings.TrimSpace(rawName)
	if s == "" {
		return ""
	}

	for {
		lower := strings.ToLower(s)
		stripped := false
		for _, prefix := range materialLeadingPrefixes {
			if strings.HasPrefix(lower, prefix) {
				rest := strings.TrimSpace(s[len(prefix):])
				if rest != "" {
					s = rest
					stripped = true
					break
				}
			}
		}
		if !stripped {
			break
		}
	}

	for {
		lower := strings.ToLower(s)
		stripped := false
		for _, suffix := range materialFormSuffixes {
			if strings.HasSuffix(lower, suffix) {
				rest := strings.TrimSpace(s[:len(s)-len(suffix)])
				if rest != "" {
					s = rest
					stripped = true
					break
				}
			}
		}
		if !stripped {
			break
		}
	}

	if s == "" {
		return ""
	}
	return casing.Title(s)
}

// formatCraftMaterial formats a raw material name with its quality grade
// ("Fine <Root>", "Poor <Root>", or bare "<Root>" for Standard).
func formatCraftMaterial(rawName string, q MaterialQuality) string {
	root := MaterialRootName(rawName)
	if root == "" {
		return ""
	}
	switch q {
	case QualityFine:
		return "Fine " + root
	case QualityPoor:
		return "Poor " + root
	default:
		return root
	}
}

// joinProseList joins non-empty phrases with natural English conjunctions
// ("A", "A and B", "A, B, and C").
func joinProseList(parts []string) string {
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	case 2:
		return parts[0] + " and " + parts[1]
	default:
		return strings.Join(parts[:len(parts)-1], ", ") + ", and " + parts[len(parts)-1]
	}
}

// dedupeStrings returns a slice containing the first occurrence of each
// non-empty string in order.
func dedupeStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

// componentRoleNoun resolves the lowercase role noun for a component input from
// its template ItemSpec (NameSimple, then Name), falling back to rec.Name only
// when the template is missing or unnamed so dynamically named components never
// double their material in assembly prose.
func componentRoleNoun(rec CraftInputRecord) string {
	var raw string
	if tmpl := GetItemSpec(rec.ItemId); tmpl != nil {
		if tmpl.NameSimple != "" {
			raw = tmpl.NameSimple
		} else {
			raw = tmpl.Name
		}
	}
	if raw == "" {
		raw = rec.Name
	}
	return strings.ToLower(strings.TrimSpace(raw))
}

// collectLeafMaterials recursively gathers formatted leaf material strings from
// a component's SubInputs up to MaxCraftInputDepth levels deep.
func collectLeafMaterials(inputs []CraftInputRecord, depth int) []string {
	var out []string
	for _, rec := range inputs {
		if depth < MaxCraftInputDepth && len(rec.SubInputs) > 0 {
			out = append(out, collectLeafMaterials(rec.SubInputs, depth+1)...)
			continue
		}
		if mat := formatCraftMaterial(rec.Name, rec.Quality); mat != "" {
			out = append(out, mat)
		}
	}
	return dedupeStrings(out)
}

// componentMaker pairs a component's role noun with the crafter who made it.
type componentMaker struct {
	role  string
	maker string
}

// CraftedDescription builds natural, player-facing material, component, and
// maker prose for regular staged crafts ("component", "single", "assembly")
// with non-empty Inputs. It returns "" for nil items, uncrafted or legacy
// items, empty Inputs, and "capstone" crafts so capstones keep their curated
// lore and never list materials. Salvaged-wear flags, raw numbers, and em
// dashes are never emitted.
func (i *Item) CraftedDescription(spec ItemSpec) string {
	if i == nil || i.CraftedData == nil || len(i.CraftedData.Inputs) == 0 {
		return ""
	}
	switch i.CraftedData.CraftStage {
	case "assembly":
		return i.craftedAssemblyDescription(spec)
	case "component", "single":
		return i.craftedSimpleDescription()
	default:
		return ""
	}
}

// craftedAssemblyDescription builds assembly prose describing each component,
// any direct materials, and component/assembly maker attribution.
func (i *Item) craftedAssemblyDescription(spec ItemSpec) string {
	baseNoun := strings.ToLower(strings.TrimSpace(spec.NameSimple))
	if baseNoun == "" {
		baseNoun = strings.ToLower(strings.TrimSpace(spec.Name))
	}
	if baseNoun == "" {
		baseNoun = "item"
	}

	var compPhrases []string
	var directMats []string
	var compMakers []componentMaker
	seenMakers := make(map[componentMaker]struct{})
	assembler := strings.TrimSpace(i.MakerName)
	componentCount := 0
	allComponentsMatchAssembler := assembler != ""

	for _, rec := range i.CraftedData.Inputs {
		if rec.CraftStage != "" || len(rec.SubInputs) > 0 {
			role := componentRoleNoun(rec)
			if role == "" {
				continue
			}
			componentCount++
			phrase := ArticlePrefix(role) + role
			mats := collectLeafMaterials(rec.SubInputs, 0)
			if len(mats) == 1 {
				phrase += " of " + mats[0]
			} else if len(mats) > 1 {
				phrase += " of " + mats[0] + " with " + joinProseList(mats[1:])
			}
			compPhrases = append(compPhrases, phrase)
			maker := strings.TrimSpace(rec.MakerName)
			if maker == "" || maker != assembler {
				allComponentsMatchAssembler = false
			}
			if maker != "" {
				cm := componentMaker{role: role, maker: maker}
				if _, exists := seenMakers[cm]; !exists {
					seenMakers[cm] = struct{}{}
					compMakers = append(compMakers, cm)
				}
			}
			continue
		}
		if mat := formatCraftMaterial(rec.Name, rec.Quality); mat != "" {
			directMats = append(directMats, mat)
		}
	}
	compPhrases = dedupeStrings(compPhrases)
	directMats = dedupeStrings(directMats)

	var body string
	switch {
	case len(compPhrases) > 0 && len(directMats) > 0:
		body = "This " + baseNoun + " has " + joinProseList(compPhrases) + ", with " + joinProseList(directMats) + "."
	case len(compPhrases) > 0:
		body = "This " + baseNoun + " has " + joinProseList(compPhrases) + "."
	case len(directMats) > 0:
		body = "This " + baseNoun + " is crafted with " + joinProseList(directMats) + "."
	default:
		return ""
	}

	sentences := []string{body}
	allSameMaker := assembler != "" && componentCount > 0 && allComponentsMatchAssembler

	if allSameMaker {
		sentences = append(sentences, "Crafted and assembled by "+assembler+".")
	} else {
		if len(compMakers) > 0 {
			clauses := make([]string, len(compMakers))
			for idx, cm := range compMakers {
				if idx == 0 {
					clauses[idx] = "The " + cm.role + " was made by " + cm.maker
				} else {
					clauses[idx] = "the " + cm.role + " by " + cm.maker
				}
			}
			sentences = append(sentences, joinProseList(clauses)+".")
		}
		if assembler != "" {
			if len(compMakers) > 0 {
				sentences = append(sentences, "Assembled by "+assembler+".")
			} else {
				sentences = append(sentences, "Made by "+assembler+".")
			}
		}
	}

	return strings.Join(sentences, " ")
}

// craftedSimpleDescription builds component and single-stage craft prose.
func (i *Item) craftedSimpleDescription() string {
	rawMats := make([]string, 0, len(i.CraftedData.Inputs))
	for _, rec := range i.CraftedData.Inputs {
		if mat := formatCraftMaterial(rec.Name, rec.Quality); mat != "" {
			rawMats = append(rawMats, mat)
		}
	}
	mats := dedupeStrings(rawMats)
	if len(mats) == 0 {
		return ""
	}
	prose := "Crafted from " + joinProseList(mats) + "."
	if maker := strings.TrimSpace(i.MakerName); maker != "" {
		prose += " Made by " + maker + "."
	}
	return prose
}

// EffectiveDescription returns the item's generated CraftedDescription when
// present, and otherwise falls back to spec.Description.
func (i *Item) EffectiveDescription(spec ItemSpec) string {
	if cd := i.CraftedDescription(spec); cd != "" {
		return cd
	}
	return spec.Description
}

// HasEmbeddedMaker reports whether EffectiveDescription already embeds the
// item's MakerName so callers (look, appraise, cast identify) do not emit a
// duplicate maker line.
func (i *Item) HasEmbeddedMaker(spec ItemSpec) bool {
	return i != nil && strings.TrimSpace(i.MakerName) != "" && i.CraftedDescription(spec) != ""
}
