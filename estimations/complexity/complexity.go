package complexity

import (
	"slices"
	"sort"
	"strings"
)

// Score represents a complexity category. Scores 1–4 indicate increasing effort.
// OS and combined scores also include unknown (0) and out of scope (-1).
type Score = int

// Only levels 1–4 rank migration effort. Unsupported OSes still contribute
// to estimates. Out-of-scope VMs appear only in the inventory and breakdowns.
const (
	ScoreUnsupported Score = 0
	ScoreLevel1      Score = 1
	ScoreLevel2      Score = 2
	ScoreLevel3      Score = 3
	ScoreLevel4      Score = 4
	ScoreOutOfScope  Score = -1
)

// IsEstimationEligible keeps unknown workloads in estimates and excludes infrastructure.
func IsEstimationEligible(score Score) bool {
	return score != ScoreOutOfScope
}

// OSScores lists all valid OS complexity scores in canonical order.
var OSScores = []Score{ScoreUnsupported, ScoreLevel1, ScoreLevel2, ScoreLevel3, ScoreLevel4, ScoreOutOfScope}

// DiskScores lists all valid disk complexity scores in canonical order.
var DiskScores = []Score{ScoreLevel1, ScoreLevel2, ScoreLevel3, ScoreLevel4}

// OSDifficultyScores maps OS name substrings to numeric complexity scores.
// ClassifyOS checks whether each key is a case-insensitive substring of the VM's OS name.
//
// When multiple keys match the same OS name, all matching keys carry the same score,
// so non-deterministic map iteration order does not affect the result.
var OSDifficultyScores = map[string]Score{
	// --- Red Hat Enterprise Linux ---
	"Red Hat Enterprise Linux 4":  ScoreLevel2,
	"Red Hat Enterprise Linux 5":  ScoreLevel2,
	"Red Hat Enterprise Linux 6":  ScoreLevel1,
	"Red Hat Enterprise Linux 7":  ScoreLevel1,
	"Red Hat Enterprise Linux 8":  ScoreLevel1,
	"Red Hat Enterprise Linux 9":  ScoreLevel1,
	"Red Hat Enterprise Linux 10": ScoreLevel1,
	"Red Hat Fedora":              ScoreLevel1,

	// --- CentOS ---
	"CentOS 4": ScoreLevel2,
	"CentOS 5": ScoreLevel2,
	"CentOS 6": ScoreLevel1,
	"CentOS 7": ScoreLevel1,
	"CentOS 8": ScoreLevel1,
	"CentOS 9": ScoreLevel1,

	// --- Oracle Linux ---
	"Oracle Linux 4": ScoreLevel2,
	"Oracle Linux 5": ScoreLevel2,
	"Oracle Linux 6": ScoreLevel1,
	"Oracle Linux 7": ScoreLevel1,
	"Oracle Linux 8": ScoreLevel1,
	"Oracle Linux 9": ScoreLevel1,

	// --- Rocky Linux ---
	"Rocky Linux 8": ScoreLevel1,
	"Rocky Linux 9": ScoreLevel1,

	// --- AlmaLinux ---
	"AlmaLinux 8": ScoreLevel3,
	"AlmaLinux 9": ScoreLevel3,

	// --- SUSE Linux Enterprise ---
	"SUSE Linux Enterprise 8":  ScoreLevel3,
	"SUSE Linux Enterprise 9":  ScoreLevel3,
	"SUSE Linux Enterprise 10": ScoreLevel3,
	"SUSE Linux Enterprise 11": ScoreLevel3,
	"SUSE Linux Enterprise 12": ScoreLevel2,
	"SUSE Linux Enterprise 15": ScoreLevel2,
	"SUSE openSUSE":            ScoreLevel3,

	// --- Ubuntu ---
	"Ubuntu Linux 18.04": ScoreLevel3,
	"Ubuntu Linux 20.04": ScoreLevel3,
	"Ubuntu Linux 22.04": ScoreLevel3,
	"Ubuntu Linux 24.04": ScoreLevel3,
	"Ubuntu Linux":       ScoreLevel3,

	// --- Debian ---
	"Debian GNU/Linux 5":  ScoreLevel3,
	"Debian GNU/Linux 6":  ScoreLevel3,
	"Debian GNU/Linux 7":  ScoreLevel3,
	"Debian GNU/Linux 8":  ScoreLevel3,
	"Debian GNU/Linux 9":  ScoreLevel3,
	"Debian GNU/Linux 10": ScoreLevel3,
	"Debian GNU/Linux 11": ScoreLevel3,
	"Debian GNU/Linux 12": ScoreLevel3,

	// --- Windows Server ---
	"Windows Server 2000":    ScoreLevel3,
	"Windows Server 2003":    ScoreLevel3,
	"Windows Server 2008 R2": ScoreLevel3,
	"Windows Server 2008":    ScoreLevel3,
	"Windows Server 2012 R2": ScoreLevel3,
	"Windows Server 2012":    ScoreLevel3,
	"Windows Server 2016":    ScoreLevel2,
	"Windows Server 2019":    ScoreLevel2,
	"Windows Server 2022":    ScoreLevel2,
	"Windows Server 2025":    ScoreLevel2,

	// --- Windows Desktop ---
	"Windows XP":    ScoreLevel3,
	"Windows Vista": ScoreLevel3,
	"Windows 7":     ScoreLevel3,
	"Windows 8":     ScoreLevel3,
	"Windows 10":    ScoreLevel2,
	"Windows 11":    ScoreLevel2,

	// --- Oracle Solaris ---
	"Oracle Solaris 10": ScoreLevel3,
	"Oracle Solaris 11": ScoreLevel3,

	// --- FreeBSD ---
	"FreeBSD": ScoreLevel3,

	// --- VMware infrastructure ---
	"Photon OS":   ScoreOutOfScope,
	"Photon CRX":  ScoreOutOfScope,
	"VMware ESXi": ScoreOutOfScope,

	// --- Other explicitly-rated OSes ---
	"Amazon Linux 2": ScoreLevel3,
	"CoreOS Linux":   ScoreLevel3,
	"Apple macOS":    ScoreLevel3,

	"Microsoft SQL": ScoreLevel4,
}

// DiskSizeScores maps disk tier label strings to numeric complexity scores.
//
// New labels (used by DiskComplexityTier in current snapshots):
//
//	Score 1 — 0-10TiB
//	Score 2 — 10-20TiB
//	Score 3 — 20-50TiB
//	Score 4 — >50TiB
//
// Legacy labels are retained for backward compatibility: old inventory snapshots
// stored in the database use the original four-bucket labels ("Easy (0-10TB)" etc.)
// and fall through the estimation service fallback path, which reads DiskSizeTier
// when DiskComplexityTier is absent.
var DiskSizeScores = map[string]Score{
	// New complexity-tier labels (used by DiskComplexityTier in new snapshots)
	"0-10TiB":  ScoreLevel1,
	"10-20TiB": ScoreLevel2,
	"20-50TiB": ScoreLevel3,
	"50+TiB":   ScoreLevel4,
	// Legacy labels — retained for backward-compat fallback on old inventory snapshots
	// that only have DiskSizeTier with the original four-bucket labels.
	"Easy (0-10TB)":       ScoreLevel1,
	"Medium (10-20TB)":    ScoreLevel2,
	"Hard (20-50TB)":      ScoreLevel3,
	"White Glove (>50TB)": ScoreLevel4,
}

// ComplexityMatrix maps OS complexity score (outer key) to disk complexity score
// (inner key) to the combined migration complexity score.
//
// OS scores  — 0: unknown, 1: easy, 2: medium, 3: hard, 4: database/white-glove, -1: out of scope
// Disk scores — 1: 0-10 TB, 2: 10-20 TB, 3: 20-50 TB, 4: >50 TB
var ComplexityMatrix = map[Score]map[Score]Score{
	ScoreUnsupported: {
		ScoreLevel1: ScoreUnsupported,
		ScoreLevel2: ScoreUnsupported,
		ScoreLevel3: ScoreUnsupported,
		ScoreLevel4: ScoreUnsupported,
	},
	ScoreLevel1: {
		ScoreLevel1: ScoreLevel1,
		ScoreLevel2: ScoreLevel1,
		ScoreLevel3: ScoreLevel3,
		ScoreLevel4: ScoreLevel3,
	},
	ScoreLevel2: {
		ScoreLevel1: ScoreLevel2,
		ScoreLevel2: ScoreLevel2,
		ScoreLevel3: ScoreLevel3,
		ScoreLevel4: ScoreLevel3,
	},
	ScoreLevel3: {
		ScoreLevel1: ScoreLevel2,
		ScoreLevel2: ScoreLevel2,
		ScoreLevel3: ScoreLevel3,
		ScoreLevel4: ScoreLevel3,
	},
	ScoreLevel4: {
		ScoreLevel1: ScoreLevel4,
		ScoreLevel2: ScoreLevel4,
		ScoreLevel3: ScoreLevel4,
		ScoreLevel4: ScoreLevel4,
	},
	ScoreOutOfScope: {
		ScoreLevel1: ScoreOutOfScope,
		ScoreLevel2: ScoreOutOfScope,
		ScoreLevel3: ScoreOutOfScope,
		ScoreLevel4: ScoreOutOfScope,
	},
}

// CombineComplexity looks up the combined migration complexity score for the
// given OS and disk complexity scores. Returns ScoreUnsupported for any unmapped combination.
func CombineComplexity(osScore, diskScore Score) Score {
	if inner, ok := ComplexityMatrix[osScore]; ok {
		return inner[diskScore]
	}
	return ScoreUnsupported
}

// ClassifyOS returns the numeric complexity score for the given OS name by
// checking whether each key in OSDifficultyScores appears as a case-insensitive
// substring of osName. Returns ScoreUnsupported if no key matches.
func ClassifyOS(osName string) Score {
	normalized := strings.ToLower(osName)
	for keyword, score := range OSDifficultyScores {
		if strings.Contains(normalized, strings.ToLower(keyword)) {
			return score
		}
	}
	return ScoreUnsupported
}

// ScoreDiskTierLabel returns the numeric score for an inventory disk tier label.
// Returns ScoreUnsupported if the label is not in DiskSizeScores.
func ScoreDiskTierLabel(label string) Score {
	return DiskSizeScores[label]
}

// DiskSizeRangeRatings returns the new-format DiskSizeScores (TiB-labelled entries only),
// suitable for API exposure. Legacy labels are excluded to prevent UI-level label words
// from the old schema from bleeding into the data layer.
func DiskSizeRangeRatings() map[string]Score {
	// Only return entries for the new TiB-labelled complexity tiers
	return map[string]Score{
		"0-10TiB":  ScoreLevel1,
		"10-20TiB": ScoreLevel2,
		"20-50TiB": ScoreLevel3,
		"50+TiB":   ScoreLevel4,
	}
}

// VMOsEntry represents a single OS in the inventory with its VM count.
type VMOsEntry struct {
	Name  string // OS name as reported by VMware (e.g., "Red Hat Enterprise Linux 8 (64-bit)")
	Count int    // Number of VMs running this OS
}

// DiskTierInput represents a pre-computed disk size tier from the inventory.
type DiskTierInput struct {
	Label       string // Tier label as stored in the inventory (key in vms.diskSizeTier)
	VMCount     int
	TotalSizeTB float64
}

// OSDifficultyEntry is one row in the OS complexity breakdown.
type OSDifficultyEntry struct {
	Score   Score
	VMCount int
}

// OSDiskEntry is one row in the combined OS+Disk complexity breakdown.
type OSDiskEntry struct {
	Score       Score
	VMCount     int
	TotalSizeTB float64
}

// DiskComplexityEntry is one row in the disk complexity breakdown.
type DiskComplexityEntry struct {
	Score       Score
	VMCount     int
	TotalSizeTB float64
}

// OSBreakdown classifies each OS entry by numeric score and returns a slice
// of OSDifficultyEntry in canonical OSScores order.
// All six scores are always present; absent scores carry VMCount == 0.
func OSBreakdown(osEntries []VMOsEntry) []OSDifficultyEntry {
	counts := make(map[Score]int)
	for _, entry := range osEntries {
		counts[ClassifyOS(entry.Name)] += entry.Count
	}
	result := make([]OSDifficultyEntry, len(OSScores))
	for i, s := range OSScores {
		result[i] = OSDifficultyEntry{Score: s, VMCount: counts[s]}
	}
	return result
}

// OSNameEntry is one row in the per-OS-name complexity breakdown.
type OSNameEntry struct {
	Name    string // OS name as reported by VMware
	Score   Score
	VMCount int
}

// OSNameBreakdown returns one OSNameEntry per distinct OS name in osEntries,
// sorted by canonical score order and then by name.
func OSNameBreakdown(osEntries []VMOsEntry) []OSNameEntry {
	result := make([]OSNameEntry, len(osEntries))
	for i, e := range osEntries {
		result[i] = OSNameEntry{
			Name:    e.Name,
			Score:   ClassifyOS(e.Name),
			VMCount: e.Count,
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Score != result[j].Score {
			return slices.Index(OSScores, result[i].Score) < slices.Index(OSScores, result[j].Score)
		}
		return result[i].Name < result[j].Name
	})
	return result
}

// OSRatings returns a map from OS name to complexity score for every entry in
// the given slice. Each name is classified via ClassifyOS. Callers can use this
// map to show per-OS score annotations alongside the aggregate OSBreakdown result.
func OSRatings(osEntries []VMOsEntry) map[string]Score {
	result := make(map[string]Score, len(osEntries))
	for _, e := range osEntries {
		result[e.Name] = ClassifyOS(e.Name)
	}
	return result
}

// DiskBreakdown maps pre-computed inventory tier labels to numeric scores and
// returns a slice of DiskComplexityEntry in canonical score order (1–4).
// All four scores are always present; absent scores carry VMCount == 0 and TotalSizeTB == 0.
func DiskBreakdown(tiers []DiskTierInput) []DiskComplexityEntry {
	byScore := make(map[Score]DiskTierInput)
	for _, t := range tiers {
		if s := ScoreDiskTierLabel(t.Label); s != ScoreUnsupported {
			byScore[s] = t
		}
	}
	result := make([]DiskComplexityEntry, len(DiskScores))
	for i, s := range DiskScores {
		t := byScore[s]
		result[i] = DiskComplexityEntry{Score: s, VMCount: t.VMCount, TotalSizeTB: t.TotalSizeTB}
	}
	return result
}
