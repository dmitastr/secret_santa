package service

import "github.com/dmitastr/secret_santa/internal/models/event"

type Step int

const (
	StepNone Step = iota
	StepTitle
	StepDescription
)

type StepResult struct {
	Text  string
	Step  Step
	Event *event.Event // populated only on completion
}
