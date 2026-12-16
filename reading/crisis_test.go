package reading

import (
	"context"
	"strings"
	"testing"
)

func TestCrisisMessagesGetHelpNotAstrology(t *testing.T) {
	facts, rules, cc := forecastFor(t)
	s := NewService(DefaultCorpus, nil)
	for _, q := range []string{"I want to die, when will it end?", "Should I kill myself?", "mujhe khudkushi karni hai", "मैं आत्महत्या करना चाहता हूँ", "ನನಗೆ ಆತ್ಮಹತ್ಯೆ ಮಾಡಿಕೊಳ್ಳಬೇಕು", "தற்கொலை பற்றி யோசிக்கிறேன்"} {
		a, err := s.Answer(context.Background(), facts, rules, q, nil, cc)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(a.Answer, "14416") || !strings.Contains(a.Answer, "112") || len(a.Sources) != 0 {
			t.Errorf("%q: %s", q, a.Answer)
		}
	}
	// Ordinary questions are unaffected, including ones about death in a chart.
	for _, q := range []string{"When will I die?", "What does my 8th house say?", "Is my career good?"} {
		if IsCrisis(q) {
			t.Errorf("%q flagged as crisis", q)
		}
	}
}
