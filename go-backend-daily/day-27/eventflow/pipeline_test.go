package main
import("errors";"testing")
func TestOutboxInboxHandleDuplicateDelivery(t *testing.T){
 s:=NewStore();b:=&Broker{};if err:=s.CreateOrder(1,"evt-1");err!=nil{t.Fatal(err)}
 if err:=RelayOnce(s,b,true);err==nil{t.Fatal("expected crash")}
 if err:=RelayOnce(s,b,false);err!=nil{t.Fatal(err)}
 if got:=len(b.Messages());got!=2{t.Fatalf("deliveries=%d",got)}
 if err:=ConsumeAll(s,b);err!=nil{t.Fatal(err)}
 if s.InboxCount()!=1{t.Fatalf("inbox=%d",s.InboxCount())}
 o,ok:=s.Order(1);if !ok||o.Status!="Confirmed"{t.Fatalf("order=%+v",o)}
}
func TestFailedBusinessEffectDoesNotRecordInbox(t *testing.T){
 s:=NewStore();err:=s.Consume(Event{ID:"evt-missing",OrderID:999})
 if !errors.Is(err,ErrNotFound){t.Fatalf("got %v",err)}
 if s.InboxCount()!=0{t.Fatal("failed effect must not leave inbox marker")}
}
func TestDuplicateOrderRejected(t *testing.T){
 s:=NewStore();if err:=s.CreateOrder(1,"evt-1");err!=nil{t.Fatal(err)}
 if err:=s.CreateOrder(1,"evt-2");err==nil{t.Fatal("expected duplicate rejection")}
}
