package analysis

// Config represents a single solver configuration.
type Config struct {
	DrawMode        int
	MaxPlaythroughs int
}

// AllConfigs returns all 6 standard configurations: draw mode (1 or 3) × max playthroughs (3, 5, 10).
func AllConfigs() []Config {
	var configs []Config
	for _, draw := range []int{1, 3} {
		for _, passes := range []int{3, 5, 10} {
			configs = append(configs, Config{DrawMode: draw, MaxPlaythroughs: passes})
		}
	}
	return configs
}
