package worker

import (
 "context"
 "encoding/json"
 "errors"
 "log"
 "time"
 "github.com/baguskristiansianturi/Pluits-agent/internal/store"
)
type Repository interface {
 ClaimNextTask(context.Context,string,[]string)(store.Task,error)
 CompleteTask(context.Context,string,json.RawMessage)error
 FailTask(context.Context,string,string)error
}
type Worker struct { repo Repository; processor Processor; id string; pollInterval time.Duration }
func New(repo Repository,processor Processor,id string,poll time.Duration)*Worker {
 if poll<=0 { poll=2*time.Second }; if id=="" { id="pluits-agent-worker" }
 return &Worker{repo:repo,processor:processor,id:id,pollInterval:poll}
}
func(w *Worker)Run(ctx context.Context){
 ticker:=time.NewTicker(w.pollInterval); defer ticker.Stop()
 for {
  if err:=w.RunOnce(ctx); err!=nil && !errors.Is(err,context.Canceled){log.Printf("worker %s: %v",w.id,err)}
  select { case <-ctx.Done(): return; case <-ticker.C: }
 }
}
func(w *Worker)RunOnce(ctx context.Context)error{
 task,err:=w.repo.ClaimNextTask(ctx,w.id,w.processor.SupportedKinds())
 if errors.Is(err,store.ErrNoTask){return nil}; if err!=nil{return err}
 result,err:=w.processor.Process(ctx,task)
 if err!=nil { if e:=w.repo.FailTask(ctx,task.ID,err.Error());e!=nil{return e};return err }
 if len(result)==0 {result=json.RawMessage("{}")}
 if !json.Valid(result) {err=errors.New("task processor returned invalid JSON");if e:=w.repo.FailTask(ctx,task.ID,err.Error());e!=nil{return e};return err}
 return w.repo.CompleteTask(ctx,task.ID,result)
}
