package main

import (
	"context"
	"errors"
	"fmt"
	"log"
)

type Order struct {
	ID string
	Status string
	Reserved bool
	Charged bool
}

type Store struct { orders map[string]*Order }
func NewStore() *Store { return &Store{orders: make(map[string]*Order)} }

type Step struct {
	Name string
	Execute func(context.Context) error
	Compensate func(context.Context) error
}

// Run executes each step and compensates completed steps in reverse order.
func Run(ctx context.Context, steps []Step) error {
	completed := make([]Step, 0, len(steps))
	for _, step := range steps {
		if err := ctx.Err(); err != nil {
			return rollback(ctx, completed, fmt.Errorf("workflow canceled before %s: %w", step.Name, err))
		}
		if err := step.Execute(ctx); err != nil {
			return rollback(ctx, completed, fmt.Errorf("%s failed: %w", step.Name, err))
		}
		completed = append(completed, step)
	}
	return nil
}

func rollback(ctx context.Context, completed []Step, cause error) error {
	var compensationErrors []error
	for i := len(completed)-1; i >= 0; i-- {
		step := completed[i]
		if err := step.Compensate(ctx); err != nil {
			compensationErrors = append(compensationErrors, fmt.Errorf("compensate %s: %w", step.Name, err))
		}
	}
	return errors.Join(append([]error{cause}, compensationErrors...)...)
}

func main() {
	ctx := context.Background()
	store := NewStore()
	store.orders["ord-100"] = &Order{ID:"ord-100", Status:"Pending"}
	paymentShouldFail := true

	steps := []Step{
		{Name:"reserve inventory",
			Execute:func(context.Context) error { store.orders["ord-100"].Reserved=true; log.Println("inventory reserved"); return nil },
			Compensate:func(context.Context) error { store.orders["ord-100"].Reserved=false; log.Println("inventory reservation released"); return nil }},
		{Name:"charge payment",
			Execute:func(context.Context) error { if paymentShouldFail { return errors.New("payment provider declined request") }; store.orders["ord-100"].Charged=true; log.Println("payment charged"); return nil },
			Compensate:func(context.Context) error { store.orders["ord-100"].Charged=false; log.Println("payment refunded"); return nil }},
		{Name:"confirm order",
			Execute:func(context.Context) error { store.orders["ord-100"].Status="Confirmed"; log.Println("order confirmed"); return nil },
			Compensate:func(context.Context) error { store.orders["ord-100"].Status="Pending"; log.Println("order confirmation reverted"); return nil }},
	}
	if err := Run(ctx, steps); err != nil { log.Printf("saga ended with error: %v", err) }
	fmt.Printf("final order state: %+v\n", *store.orders["ord-100"])
}
