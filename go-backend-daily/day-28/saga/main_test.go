package main

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestRunSuccess(t *testing.T) {
	var calls []string
	steps := []Step{
		{Name:"one", Execute:func(context.Context) error { calls=append(calls,"do-one"); return nil }, Compensate:func(context.Context) error { calls=append(calls,"undo-one"); return nil }},
		{Name:"two", Execute:func(context.Context) error { calls=append(calls,"do-two"); return nil }, Compensate:func(context.Context) error { calls=append(calls,"undo-two"); return nil }},
	}
	if err:=Run(context.Background(),steps); err!=nil { t.Fatal(err) }
	if !reflect.DeepEqual(calls,[]string{"do-one","do-two"}) { t.Fatalf("calls=%v",calls) }
}

func TestRunCompensatesInReverseOrder(t *testing.T) {
	var calls []string
	boom:=errors.New("payment declined")
	steps:=[]Step{
		{Name:"reserve",Execute:func(context.Context)error{calls=append(calls,"reserve");return nil},Compensate:func(context.Context)error{calls=append(calls,"release");return nil}},
		{Name:"charge",Execute:func(context.Context)error{calls=append(calls,"charge");return nil},Compensate:func(context.Context)error{calls=append(calls,"refund");return nil}},
		{Name:"confirm",Execute:func(context.Context)error{calls=append(calls,"confirm");return boom},Compensate:func(context.Context)error{calls=append(calls,"revert");return nil}},
	}
	err:=Run(context.Background(),steps)
	if !errors.Is(err,boom) { t.Fatalf("expected cause, got %v",err) }
	want:=[]string{"reserve","charge","confirm","refund","release"}
	if !reflect.DeepEqual(calls,want) { t.Fatalf("calls=%v want=%v",calls,want) }
}

func TestCompensationFailureIsReturned(t *testing.T) {
	compErr:=errors.New("refund service unavailable")
	steps:=[]Step{
		{Name:"charge",Execute:func(context.Context)error{return nil},Compensate:func(context.Context)error{return compErr}},
		{Name:"ship",Execute:func(context.Context)error{return errors.New("shipping failed")},Compensate:func(context.Context)error{return nil}},
	}
	err:=Run(context.Background(),steps)
	if !errors.Is(err,compErr) { t.Fatalf("expected compensation error, got %v",err) }
}
