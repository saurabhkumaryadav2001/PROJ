package main
import "fmt"
func main(){
 store:=NewStore(); broker:=&Broker{}
 if err:=store.CreateOrder(101,"evt-order-101");err!=nil{panic(err)}
 fmt.Println("1. Order and outbox event saved atomically")
 if err:=RelayOnce(store,broker,true);err!=nil{fmt.Println("2. Relay failure:",err)}
 if err:=RelayOnce(store,broker,false);err!=nil{panic(err)}
 fmt.Printf("3. Broker deliveries: %d (duplicate expected)\n",len(broker.Messages()))
 if err:=ConsumeAll(store,broker);err!=nil{panic(err)}
 order,_:=store.Order(101)
 fmt.Printf("4. Inbox rows: %d\n",store.InboxCount())
 fmt.Printf("5. Final order status: %s (business effect applied once)\n",order.Status)
}
