package worker

import (
 "context"
 "encoding/json"
 "fmt"
 "time"
 "github.com/baguskristiansianturi/Pluits-agent/internal/store"
)

type Processor interface {
 SupportedKinds() []string
 Process(context.Context, store.Task) (json.RawMessage, error)
}
type BuiltinProcessor struct{}
func NewBuiltinProcessor() BuiltinProcessor { return BuiltinProcessor{} }
func (BuiltinProcessor) SupportedKinds() []string { return []string{"maintenance"} }
func (BuiltinProcessor) Process(ctx context.Context, task store.Task) (json.RawMessage,error) {
 if err:=ctx.Err(); err!=nil { return nil,err }
 if task.Kind!="maintenance" { return nil,fmt.Errorf("unsupported task kind: %s",task.Kind) }
 result:=struct {
  Outcome string "json:\"outcome\""
  Message string "json:\"message\""
  Checked time.Time "json:\"checked_at\""
 }{"completed","Worker maintenance check completed. External integrations are not enabled yet.",time.Now().UTC()}
 return json.Marshal(result)
}
