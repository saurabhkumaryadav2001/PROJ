package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "fmt"
 "log"
 "os"
 "os/signal"
 "syscall"
 "time"

 _ "github.com/microsoft/go-mssqldb"
 "github.com/segmentio/kafka-go"
)

type OrderCreated struct {
 OrderID int64 `json:"order_id"`
 CustomerID int64 `json:"customer_id"`
 Amount float64 `json:"amount"`
}

// Inbox insert and business update share one SQL transaction.
func processOnce(ctx context.Context, db *sql.DB, eventID string, e OrderCreated) error {
 tx, err := db.BeginTx(ctx,nil); if err != nil { return err }
 defer tx.Rollback()
 _, err = tx.ExecContext(ctx,`INSERT dbo.Inbox(EventId) VALUES(@p1)`,eventID)
 if err != nil {
  // Teaching placeholder: replace with typed mssql.Error Number 2601/2627.
  if isDuplicateKey(err) { return nil }
  return fmt.Errorf("insert inbox: %w",err)
 }
 _, err = tx.ExecContext(ctx,`UPDATE dbo.Orders SET Status='Confirmed' WHERE OrderId=@p1 AND CustomerId=@p2`,e.OrderID,e.CustomerID)
 if err != nil { return fmt.Errorf("business update: %w",err) }
 return tx.Commit()
}
func isDuplicateKey(err error) bool {
 s:=err.Error()
 for _, marker:=range []string{"2627","2601","duplicate key"} {
  for i:=0;i+len(marker)<=len(s);i++ { if s[i:i+len(marker)]==marker { return true } }
 }
 return false
}
func main() {
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM); defer stop()
 dsn,brokers:=os.Getenv("SQLSERVER_DSN"),os.Getenv("KAFKA_BROKERS")
 if dsn==""||brokers=="" { log.Fatal("set SQLSERVER_DSN and KAFKA_BROKERS") }
 db,err:=sql.Open("sqlserver",dsn); if err!=nil { log.Fatal(err) }; defer db.Close()
 db.SetMaxOpenConns(20); db.SetMaxIdleConns(10); db.SetConnMaxLifetime(30*time.Minute)
 if err=db.PingContext(ctx); err!=nil { log.Fatal(err) }
 r:=kafka.NewReader(kafka.ReaderConfig{Brokers:[]string{brokers},Topic:"orders.created",GroupID:"order-inbox-consumer-v1",MinBytes:1,MaxBytes:10e6,CommitInterval:0})
 defer r.Close()
 for {
  msg,err:=r.FetchMessage(ctx); if err!=nil { if ctx.Err()!=nil{return}; log.Printf("fetch: %v",err); continue }
  var env struct { EventID string `json:"event_id"`; EventType string `json:"event_type"`; Payload json.RawMessage `json:"payload"` }
  if err=json.Unmarshal(msg.Value,&env); err!=nil||env.EventID==""||env.EventType!="OrderCreated" {
   log.Printf("invalid envelope at offset %d; route to durable DLQ before committing",msg.Offset); continue
  }
  var event OrderCreated
  if err=json.Unmarshal(env.Payload,&event); err!=nil { log.Printf("invalid payload; route to durable DLQ before committing"); continue }
  workCtx,cancel:=context.WithTimeout(ctx,5*time.Second)
  err=processOnce(workCtx,db,env.EventID,event); cancel()
  if err!=nil { log.Printf("processing failed; offset left uncommitted: %v",err); continue }
  if err=r.CommitMessages(ctx,msg); err!=nil { log.Printf("offset commit failed; safe redelivery: %v",err) }
 }
}
