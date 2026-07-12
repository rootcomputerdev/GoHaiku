package gohaiku

type Options struct {
	Temperature      float64 `json:"temperature,omitempty"`
	TopP             float64 `json:"top_p,omitempty"`
	TopK             int     `json:"top_k,omitempty"`
	MinP             float64 `json:"min_p,omitempty"`
	FrequencyPenalty float64 `json:"frequency_penalty,omitempty"`
	PresencePenalty  float64 `json:"presence_penalty,omitempty"`
	NoRepeatNGram    int     `json:"no_repeat_ngram,omitempty"`
	MaxNewTokens     int     `json:"max_new_tokens,omitempty"`
	SamplerMode      string  `json:"sampler_mode,omitempty"`
	ReturnMetadata   bool    `json:"return_metadata,omitempty"`
}
