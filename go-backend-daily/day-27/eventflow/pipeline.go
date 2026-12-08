package main

import (
 "errors"
 "fmt"
 "sync"
 "time"
)

var ErrNotFound = errors.New("not found")
type Order struct { ID int; Status string }
type Event struct { ID string; Type string; OrderID int; CreatedAt time.Time }
type Store struct { mu sync.Mutex; orders map[int]Order; outbox map[string]Event; inbox map[string]bool }
func NewStore() *Store { return &Store{orders:map[int]Order{},outbox:map[string]Event{},inbox:map[string]bool{}} }

// CreateOrder models one SQL transaction: business row and outbox event commit together.
func (s *Store) CreateOrder(id int,eventID string) error {
 s.mu.Lock(); defer s.mu.Unlock()
 if _,ok:=s.orders[id]; ok { return fmt.Errorf("order %d exists",id) }
 if _,ok:=s.outbox[eventID]; ok { return fmt.Errorf("event %s exists",eventID) }
 s.orders[id]=Order{ID:id,Status:"Created"}
 s.outbox[eventID]=Event{ID:eventID,Type:"OrderCreated",OrderID:id,CreatedAt:time.Now().UTC()}
 return nil
}
func (s *Store) PendingEvents() []Event {
 s.mu.Lock(); defer s.mu.Unlock()
 out:=make([]Event,0,len(s.outbox)); for _,e:=range s.outbox { out=append(out,e) }; return out
}
func (s *Store) MarkPublished(id string) { s.mu.Lock(); defer s.mu.Unlock(); delete(s.outbox,id) }

// Consume models one consumer SQL transaction: Inbox marker + local business effect.
func (s *Store) Consume(e Event) error {
 s.mu.Lock(); defer s.mu.Unlock()
 if s.inbox[e.ID] { return nil }
 o,ok:=s.orders[e.OrderID]; if !ok { return ErrNotFound }
 s.inbox[e.ID]=true; o.Status="Confirmed"; s.orders[e.OrderID]=o
 return nil
}
func (s *Store) Order(id int)(Order,bool){s.mu.Lock();defer s.mu.Unlock();o,ok:=s.orders[id];return o,ok}
func (s *Store) InboxCount()int{s.mu.Lock();defer s.mu.Unlock();return len(s.inbox)}

type Broker struct{mu sync.Mutex; messages []Event}
func(b *Broker)Publish(e Event){b.mu.Lock();defer b.mu.Unlock();b.messages=append(b.messages,e)}
func(b *Broker)Messages()[]Event{b.mu.Lock();defer b.mu.Unlock();return append([]Event(nil),b.messages...)}

// RelayOnce simulates the crash window after broker ack but before Published update.
func RelayOnce(s *Store,b *Broker,crash bool)error{
 for _,e:=range s.PendingEvents(){b.Publish(e);if crash{return errors.New("simulated relay crash after publish")};s.MarkPublished(e.ID)}
 return nil
}
func ConsumeAll(s *Store,b *Broker)error{for _,e:=range b.Messages(){if err:=s.Consume(e);err!=nil{return err}};return nil}
