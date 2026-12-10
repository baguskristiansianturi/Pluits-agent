package worker
import("context";"encoding/json";"errors";"testing";"time";"github.com/baguskristiansianturi/Pluits-agent/internal/store")
type fakeRepo struct{task store.Task;claimed,completed,failed bool}
func(f *fakeRepo)ClaimNextTask(_ context.Context,_ string,kinds []string)(store.Task,error){for _,k:=range kinds{if k==f.task.Kind&&!f.claimed{f.claimed=true;return f.task,nil}};return store.Task{},store.ErrNoTask}
func(f *fakeRepo)CompleteTask(context.Context,string,json.RawMessage)error{f.completed=true;return nil}
func(f *fakeRepo)FailTask(context.Context,string,string)error{f.failed=true;return nil}
type fakeProcessor struct{result json.RawMessage;err error}
func(p fakeProcessor)SupportedKinds()[]string{return []string{"maintenance"}}
func(p fakeProcessor)Process(context.Context,store.Task)(json.RawMessage,error){return p.result,p.err}
func TestRunOnceCompletes(t *testing.T){r:=&fakeRepo{task:store.Task{ID:"1",Kind:"maintenance"}};w:=New(r,fakeProcessor{result:json.RawMessage("{\"ok\":true}")},"test",time.Millisecond);if e:=w.RunOnce(context.Background());e!=nil{t.Fatal(e)};if !r.completed||r.failed{t.Fatal("task was not completed cleanly")}}
func TestUnsupportedTaskRemainsQueued(t *testing.T){r:=&fakeRepo{task:store.Task{ID:"2",Kind:"research"}};w:=New(r,fakeProcessor{},"test",time.Millisecond);if e:=w.RunOnce(context.Background());e!=nil{t.Fatal(e)};if r.claimed{t.Fatal("unsupported task was claimed")}}
func TestProcessorFailureIsRecorded(t *testing.T){r:=&fakeRepo{task:store.Task{ID:"3",Kind:"maintenance"}};w:=New(r,fakeProcessor{err:errors.New("expected")},"test",time.Millisecond);if e:=w.RunOnce(context.Background());e==nil{t.Fatal("expected processor error")};if !r.failed||r.completed{t.Fatal("failure was not recorded")}}
