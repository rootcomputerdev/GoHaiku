package gohaiku

func Precise() Options {
	return Options{
		Temperature:      0.20,
		TopP:             0.55,
		MinP:             0.04,
		FrequencyPenalty: 0.05,
		PresencePenalty:  0.02,
		NoRepeatNGram:    4,
		SamplerMode:      "precise",
	}
}

func Balanced() Options {
	return Options{
		Temperature:      0.45,
		TopP:             0.85,
		MinP:             0.04,
		FrequencyPenalty: 0.04,
		PresencePenalty:  0.02,
		NoRepeatNGram:    4,
		SamplerMode:      "balanced",
	}
}

func Creative() Options {
	return Options{
		Temperature:      0.85,
		TopP:             0.95,
		MinP:             0.02,
		FrequencyPenalty: 0.03,
		PresencePenalty:  0.04,
		NoRepeatNGram:    4,
		SamplerMode:      "creative",
	}
}
