package gui

import (
	"fmt"
	"math"
	"strings"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/transcript"
)

func (s *Service) SaveCaptionWords(dir, revision string, words []transcript.Word) (EditResult, error) {
	return s.changePlan(dir, revision, func(pl *plan.Plan) (plan.Ref, error) {
		var lastStart float64
		for i, word := range words {
			word.Text = strings.TrimSpace(word.Text)
			if word.Text == "" || math.IsNaN(word.Start) || math.IsNaN(word.End) ||
				word.Start < lastStart || word.End <= word.Start || word.End > pl.Duration()+0.001 {
				return plan.Ref{}, fmt.Errorf("caption word %d needs text and an ordered time range within the video", i+1)
			}
			words[i] = word
			lastStart = word.Start
		}
		pl.Captions.Words = words
		return plan.Ref{}, nil
	})
}
