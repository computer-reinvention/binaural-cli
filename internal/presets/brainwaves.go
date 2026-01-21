package presets

func init() {
	// Delta (0.5-4 Hz) - Deep Sleep
	Register(&Preset{
		Name:        "delta-deep-sleep",
		DisplayName: "Deep Sleep",
		Category:    CategoryDelta,
		BeatFreq:    2.0,
		Carrier:     150,
		Description: "Restorative deep sleep",
	})
	Register(&Preset{
		Name:        "delta-healing",
		DisplayName: "Healing",
		Category:    CategoryDelta,
		BeatFreq:    1.5,
		Carrier:     180,
		Description: "Healing and regeneration",
	})

	// Theta (4-8 Hz) - Meditation
	Register(&Preset{
		Name:        "theta-meditation",
		DisplayName: "Deep Meditation",
		Category:    CategoryTheta,
		BeatFreq:    6.0,
		Carrier:     200,
		Description: "Deep meditative state",
	})
	Register(&Preset{
		Name:        "theta-creativity",
		DisplayName: "Creativity",
		Category:    CategoryTheta,
		BeatFreq:    5.5,
		Carrier:     220,
		Description: "Creative visualization",
	})
	Register(&Preset{
		Name:        "theta-learning",
		DisplayName: "Learning",
		Category:    CategoryTheta,
		BeatFreq:    7.5,
		Carrier:     190,
		Description: "Memory retention",
	})

	// Alpha (8-13 Hz) - Relaxation
	Register(&Preset{
		Name:        "alpha-relaxation",
		DisplayName: "Relaxation",
		Category:    CategoryAlpha,
		BeatFreq:    10.0,
		Carrier:     200,
		Description: "Calm, relaxed state",
	})
	Register(&Preset{
		Name:        "alpha-light-meditation",
		DisplayName: "Light Meditation",
		Category:    CategoryAlpha,
		BeatFreq:    9.0,
		Carrier:     210,
		Description: "Stress relief",
	})
	Register(&Preset{
		Name:        "alpha-calm-focus",
		DisplayName: "Calm Focus",
		Category:    CategoryAlpha,
		BeatFreq:    11.0,
		Carrier:     250,
		Description: "Relaxed focus",
	})

	// Beta (13-30 Hz) - Focus
	Register(&Preset{
		Name:        "beta-focus",
		DisplayName: "Focus",
		Category:    CategoryBeta,
		BeatFreq:    18.0,
		Carrier:     300,
		Description: "Deep concentration",
	})
	Register(&Preset{
		Name:        "beta-alertness",
		DisplayName: "Alertness",
		Category:    CategoryBeta,
		BeatFreq:    15.0,
		Carrier:     280,
		Description: "Wakefulness and alertness",
	})
	Register(&Preset{
		Name:        "beta-problem-solving",
		DisplayName: "Problem Solving",
		Category:    CategoryBeta,
		BeatFreq:    20.0,
		Carrier:     320,
		Description: "Analytical thinking",
	})

	// Gamma (30-50 Hz) - Peak Performance
	Register(&Preset{
		Name:        "gamma-insight",
		DisplayName: "Insight",
		Category:    CategoryGamma,
		BeatFreq:    40.0,
		Carrier:     400,
		Description: "Peak cognition and insight",
	})
	Register(&Preset{
		Name:        "gamma-memory",
		DisplayName: "Memory",
		Category:    CategoryGamma,
		BeatFreq:    35.0,
		Carrier:     380,
		Description: "Memory consolidation",
	})
}
