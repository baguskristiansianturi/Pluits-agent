package main

import (
 "context"
 "errors"
 "log"
 "net/http"
 "os"
 "os/signal"
 "syscall"
 "time"
 "github.com/jackc/pgx/v5/pgxpool"
 "github.com/baguskristiansianturi/Pluits-agent/internal/config"
 "github.com/baguskristiansianturi/Pluits-agent/internal/httpapi"
 "github.com/baguskristiansianturi/Pluits-agent/internal/store"
 "github.com/baguskristiansianturi/Pluits-agent/internal/worker"
)
func main(){
 cfg,err:=config.Load();if err!=nil{log.Fatalf("configuration: %v",err)}
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
 pool,err:=pgxpool.New(ctx,cfg.DatabaseURL);if err!=nil{log.Fatalf("database config: %v",err)};defer pool.Close()
 if err:=pool.Ping(ctx);err!=nil{log.Fatalf("database unavailable: %v",err)}
 repo:=store.New(pool)
 runCtx,stopWorkers:=context.WithCancel(context.Background());defer stopWorkers()
 backgroundWorker:=worker.New(repo,worker.NewBuiltinProcessor(),"pluits-agent-worker-1",2*time.Second)
 go backgroundWorker.Run(runCtx)
 handler:=httpapi.New(cfg.OwnerToken,repo)
 srv:=&http.Server{Addr:cfg.HTTPAddr,Handler:handler,ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:20*time.Second,IdleTimeout:60*time.Second}
 go func(){log.Printf("PLUITS Agent API listening on %s",cfg.HTTPAddr);if err:=srv.ListenAndServe();err!=nil&&!errors.Is(err,http.ErrServerClosed){log.Fatalf("http server: %v",err)}}()
 stop:=make(chan os.Signal,1);signal.Notify(stop,syscall.SIGINT,syscall.SIGTERM);<-stop
 stopWorkers()
 shutdownCtx,shutdownCancel:=context.WithTimeout(context.Background(),10*time.Second);defer shutdownCancel()
 if err:=srv.Shutdown(shutdownCtx);err!=nil{log.Printf("graceful shutdown: %v",err)}
}
