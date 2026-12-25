package algorithm

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	wordNGramVersion      = 1
	wordNGramMaxOrder     = 4
	wordNGramMaxGenerated = 30
)

// WordNGramAlgorithm predicts words from observed contexts of up to four words.
type WordNGramAlgorithm struct{}

type wordNGramState struct {
	Version     int                              `json:"version"`
	MaxOrder    int                              `json:"max_order"`
	Transitions map[string][]wordNGramTransition `json:"transitions"`
}

type wordNGramTransition struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

// NewWordNGramAlgorithm creates a variable-order word n-gram algorithm.
func NewWordNGramAlgorithm() Algorithm {
	return &WordNGramAlgorithm{}
}

// Train adds next-word observations from data to the previous model state.
func (a *WordNGramAlgorithm) Train(previousState []byte, data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, ErrEmptyTraining
	}
	if !utf8.Valid(data) {
		return nil, errors.New("training data must use UTF-8 encoding")
	}

	tokens := strings.Fields(string(data))
	if len(tokens) == 0 {
		return nil, ErrEmptyTraining
	}

	state := wordNGramState{
		Version:     wordNGramVersion,
		MaxOrder:    wordNGramMaxOrder,
		Transitions: make(map[string][]wordNGramTransition),
	}
	if len(previousState) > 0 {
		if err := json.Unmarshal(previousState, &state); err != nil {
			return nil, fmt.Errorf("decode word n-gram state: %w", err)
		}
		if err := wordNGramValidateState(state); err != nil {
			return nil, err
		}
	}
	if len(tokens) < 2 && len(previousState) == 0 {
		return nil, ErrEmptyTraining
	}

	for position := 1; position < len(tokens); position++ {
		maxOrder := position
		if maxOrder > wordNGramMaxOrder {
			maxOrder = wordNGramMaxOrder
		}
		for order := 1; order <= maxOrder; order++ {
			key, err := wordNGramContextKey(tokens[position-order : position])
			if err != nil {
				return nil, fmt.Errorf("encode word context: %w", err)
			}
			next := tokens[position]
			choices := state.Transitions[key]
			found := false
			for i := range choices {
				if choices[i].Word == next {
					choices[i].Count++
					found = true
					break
				}
			}
			if !found {
				choices = append(choices, wordNGramTransition{Word: next, Count: 1})
			}
			state.Transitions[key] = choices
		}
	}

	encoded, err := json.Marshal(state)
	if err != nil {
		return nil, fmt.Errorf("encode word n-gram state: %w", err)
	}
	return encoded, nil
}

// Predict uses the longest matching context, backing off to shorter contexts.
func (a *WordNGramAlgorithm) Predict(stateBytes []byte, input []byte) ([]byte, error) {
	if len(input) == 0 || !utf8.Valid(input) {
		return nil, ErrNoMatch
	}
	tokens := strings.Fields(string(input))
	if len(tokens) == 0 {
		return nil, ErrNoMatch
	}

	var state wordNGramState
	if err := json.Unmarshal(stateBytes, &state); err != nil {
		return nil, fmt.Errorf("decode word n-gram state: %w", err)
	}
	if err := wordNGramValidateState(state); err != nil {
		return nil, err
	}

	generated := make([]string, 0, wordNGramMaxGenerated)
	for range wordNGramMaxGenerated {
		next, ok := wordNGramFindNext(state, tokens)
		if !ok {
			if len(generated) == 0 {
				return nil, ErrNoMatch
			}
			break
		}
		generated = append(generated, next)
		tokens = append(tokens, next)
	}
	if len(generated) == 0 {
		return nil, ErrNoContinuation
	}
	return []byte(strings.Join(generated, " ")), nil
}

func wordNGramFindNext(state wordNGramState, context []string) (string, bool) {
	maxOrder := len(context)
	if maxOrder > state.MaxOrder {
		maxOrder = state.MaxOrder
	}
	for order := maxOrder; order > 0; order-- {
		key, err := wordNGramContextKey(context[len(context)-order:])
		if err != nil {
			return "", false
		}
		choices := state.Transitions[key]
		if len(choices) == 0 {
			continue
		}

		best := choices[0]
		for _, choice := range choices[1:] {
			if choice.Count > best.Count {
				best = choice
			}
		}
		return best.Word, true
	}
	return "", false
}

func wordNGramContextKey(context []string) (string, error) {
	encoded, err := json.Marshal(context)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func wordNGramValidateState(state wordNGramState) error {
	if state.Version != wordNGramVersion || state.MaxOrder < 1 || state.MaxOrder > wordNGramMaxOrder || len(state.Transitions) == 0 {
		return errors.New("invalid word n-gram state")
	}
	for _, choices := range state.Transitions {
		if len(choices) == 0 {
			return errors.New("invalid word n-gram transitions")
		}
		for _, choice := range choices {
			if choice.Word == "" || choice.Count <= 0 {
				return errors.New("invalid word n-gram transition")
			}
		}
	}
	return nil
}
