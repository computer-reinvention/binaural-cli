package presets

import (
	"fmt"
	"sort"
	"strings"
)

// Category represents a brainwave category.
type Category string

const (
	CategoryDelta Category = "delta"
	CategoryTheta Category = "theta"
	CategoryAlpha Category = "alpha"
	CategoryBeta  Category = "beta"
	CategoryGamma Category = "gamma"
)

// CategoryInfo provides information about a brainwave category.
type CategoryInfo struct {
	Name        string
	FreqRange   string
	Description string
}

// Categories maps category constants to their info.
var Categories = map[Category]CategoryInfo{
	CategoryDelta: {
		Name:        "Delta",
		FreqRange:   "0.5-4 Hz",
		Description: "Deep Sleep",
	},
	CategoryTheta: {
		Name:        "Theta",
		FreqRange:   "4-8 Hz",
		Description: "Meditation",
	},
	CategoryAlpha: {
		Name:        "Alpha",
		FreqRange:   "8-13 Hz",
		Description: "Relaxation",
	},
	CategoryBeta: {
		Name:        "Beta",
		FreqRange:   "13-30 Hz",
		Description: "Focus",
	},
	CategoryGamma: {
		Name:        "Gamma",
		FreqRange:   "30-50 Hz",
		Description: "Peak Performance",
	},
}

// Preset represents a binaural beat preset configuration.
type Preset struct {
	Name        string   // Unique identifier (e.g., "alpha-relaxation")
	DisplayName string   // Human-readable name
	Category    Category // Brainwave category
	BeatFreq    float64  // Binaural beat frequency (Hz)
	Carrier     float64  // Carrier frequency (Hz)
	Description string   // Purpose/effect description
}

// registry holds all registered presets.
var registry = make(map[string]*Preset)

// Register adds a preset to the registry.
func Register(preset *Preset) {
	registry[preset.Name] = preset
}

// Get retrieves a preset by name.
func Get(name string) (*Preset, error) {
	preset, ok := registry[name]
	if !ok {
		return nil, fmt.Errorf("preset not found: %s", name)
	}
	return preset, nil
}

// GetAll returns all registered presets.
func GetAll() []*Preset {
	presets := make([]*Preset, 0, len(registry))
	for _, p := range registry {
		presets = append(presets, p)
	}
	// Sort by category then name
	sort.Slice(presets, func(i, j int) bool {
		if presets[i].Category != presets[j].Category {
			return categoryOrder(presets[i].Category) < categoryOrder(presets[j].Category)
		}
		return presets[i].Name < presets[j].Name
	})
	return presets
}

// GetByCategory returns all presets in a given category.
func GetByCategory(category Category) []*Preset {
	var presets []*Preset
	for _, p := range registry {
		if p.Category == category {
			presets = append(presets, p)
		}
	}
	sort.Slice(presets, func(i, j int) bool {
		return presets[i].Name < presets[j].Name
	})
	return presets
}

// ListNames returns all preset names.
func ListNames() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Exists checks if a preset exists.
func Exists(name string) bool {
	_, ok := registry[name]
	return ok
}

// Search finds presets matching a query string.
func Search(query string) []*Preset {
	query = strings.ToLower(query)
	var matches []*Preset
	for _, p := range registry {
		if strings.Contains(strings.ToLower(p.Name), query) ||
			strings.Contains(strings.ToLower(p.DisplayName), query) ||
			strings.Contains(strings.ToLower(p.Description), query) {
			matches = append(matches, p)
		}
	}
	return matches
}

// categoryOrder returns the sort order for categories.
func categoryOrder(c Category) int {
	switch c {
	case CategoryDelta:
		return 0
	case CategoryTheta:
		return 1
	case CategoryAlpha:
		return 2
	case CategoryBeta:
		return 3
	case CategoryGamma:
		return 4
	default:
		return 99
	}
}

// ParseCategory converts a string to a Category.
func ParseCategory(s string) (Category, bool) {
	switch strings.ToLower(s) {
	case "delta":
		return CategoryDelta, true
	case "theta":
		return CategoryTheta, true
	case "alpha":
		return CategoryAlpha, true
	case "beta":
		return CategoryBeta, true
	case "gamma":
		return CategoryGamma, true
	default:
		return "", false
	}
}
