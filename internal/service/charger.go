package service

import "math/rand"

type Charger interface {
	Charge(amountCents int64) bool
}

type RandomCharger struct{}

func (RandomCharger) Charge(amountCents int64) bool {
	return rand.Intn(2) == 0
}

type StaticCharger struct {
	Succeed bool
}

func (c StaticCharger) Charge(amountCents int64) bool {
	return c.Succeed
}
