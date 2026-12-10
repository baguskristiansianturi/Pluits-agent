package store

import (
 "context"
 "encoding/json"
 "errors"
 "time"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgxpool"
)

var (
 ErrNotFound = errors.New("task not found")
 ErrNoTask = errors.New("no eligible task")
)

type Store struct { db *pgxpool.Pool }
type Task struct {
 ID string "json:\"id\""
 Title string "json:\"title\""
 Kind string "json:\"kind\""
 Status string "json:\"status\""
 Payload json.RawMessage "json:\"payload\""
 Result json.RawMessage "json:\"result,omitempty\""
 AttemptCount int "json:\"attempt_count\""
 MaxAttempts int "json:\"max_attempts\""
 LastError string "json:\"last_error,omitempty\""
 CreatedAt time.Time "json:\"created_at\""
 StartedAt *time.Time "json:\"started_at,omitempty\""
 FinishedAt *time.Time "json:\"finished_at,omitempty\""
}

func New(db *pgxpool.Pool) *Store { return &Store{db: db} }
func (s *Store) Ping(ctx context.Context) error { return s.db.Ping(ctx) }

const taskColumns = "task.id::text,task.title,task.kind,task.status,task.payload,task.result,task.attempt_count,task.max_attempts,COALESCE(task.error_summary,''),task.created_at,task.started_at,task.finished_at"

func scanTask(row pgx.Row) (Task,error) {
 var t Task
 err:=row.Scan(&t.ID,&t.Title,&t.Kind,&t.Status,&t.Payload,&t.Result,&t.AttemptCount,&t.MaxAttempts,&t.LastError,&t.CreatedAt,&t.StartedAt,&t.FinishedAt)
 return t,err
}
func (s *Store) CreateTask(ctx context.Context,title,kind string,payload json.RawMessage)(Task,error) {
 query:="INSERT INTO agent_tasks(title,kind,payload) VALUES($1,$2,$3) RETURNING id::text,title,kind,status,payload,result,attempt_count,max_attempts,COALESCE(error_summary,''),created_at,started_at,finished_at"
 return scanTask(s.db.QueryRow(ctx,query,title,kind,payload))
}
func (s *Store) ListTasks(ctx context.Context,limit int)([]Task,error) {
 query:="SELECT id::text,title,kind,status,payload,result,attempt_count,max_attempts,COALESCE(error_summary,''),created_at,started_at,finished_at FROM agent_tasks ORDER BY created_at DESC LIMIT $1"
 rows,err:=s.db.Query(ctx,query,limit);if err!=nil{return nil,err};defer rows.Close()
 items:=make([]Task,0)
 for rows.Next(){t,e:=scanTask(rows);if e!=nil{return nil,e};items=append(items,t)}
 if e:=rows.Err();e!=nil{return nil,e};return items,nil
}
func (s *Store) GetTask(ctx context.Context,id string)(Task,error) {
 query:="SELECT id::text,title,kind,status,payload,result,attempt_count,max_attempts,COALESCE(error_summary,''),created_at,started_at,finished_at FROM agent_tasks WHERE id=$1"
 t,err:=scanTask(s.db.QueryRow(ctx,query,id));if errors.Is(err,pgx.ErrNoRows){return Task{},ErrNotFound};return t,err
}
func (s *Store) ClaimNextTask(ctx context.Context,workerID string,kinds []string)(Task,error) {
 if len(kinds)==0{return Task{},ErrNoTask}
 _,err:=s.db.Exec(ctx,"UPDATE agent_tasks SET status='failed',error_summary='worker lease expired after maximum attempts',finished_at=now(),claimed_by=NULL,lease_expires_at=NULL,updated_at=now() WHERE status='running' AND lease_expires_at<now() AND attempt_count>=max_attempts")
 if err!=nil{return Task{},err}
 query:="WITH candidate AS (SELECT id FROM agent_tasks WHERE kind=ANY($2) AND ((status='queued' AND next_attempt_at<=now()) OR (status='running' AND lease_expires_at<now() AND attempt_count<max_attempts)) ORDER BY created_at ASC FOR UPDATE SKIP LOCKED LIMIT 1) UPDATE agent_tasks AS task SET status='running',attempt_count=task.attempt_count+1,claimed_by=$1,lease_expires_at=now()+interval '5 minutes',started_at=COALESCE(task.started_at,now()),updated_at=now() FROM candidate WHERE task.id=candidate.id RETURNING "+taskColumns
 t,err:=scanTask(s.db.QueryRow(ctx,query,workerID,kinds));if errors.Is(err,pgx.ErrNoRows){return Task{},ErrNoTask};return t,err
}
func (s *Store) CompleteTask(ctx context.Context,id string,result json.RawMessage)error {
 tag,err:=s.db.Exec(ctx,"UPDATE agent_tasks SET status='completed',result=$2,error_summary=NULL,claimed_by=NULL,lease_expires_at=NULL,finished_at=now(),updated_at=now() WHERE id=$1 AND status='running'",id,result)
 if err!=nil{return err};if tag.RowsAffected()==0{return ErrNotFound};return nil
}
func (s *Store) FailTask(ctx context.Context,id,message string)error {
 query:="UPDATE agent_tasks SET status=CASE WHEN attempt_count<max_attempts THEN 'queued' ELSE 'failed' END,error_summary=left($2,2000),claimed_by=NULL,lease_expires_at=NULL,next_attempt_at=CASE WHEN attempt_count<max_attempts THEN now()+make_interval(secs=>LEAST(attempt_count*15,300)) ELSE next_attempt_at END,finished_at=CASE WHEN attempt_count<max_attempts THEN NULL ELSE now() END,updated_at=now() WHERE id=$1 AND status='running'"
 tag,err:=s.db.Exec(ctx,query,id,message);if err!=nil{return err};if tag.RowsAffected()==0{return ErrNotFound};return nil
}
