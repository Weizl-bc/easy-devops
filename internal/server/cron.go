package server

import (
	"log"
	"strings"
	"sync"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/model"
	"github.com/Weizl-bc/easy-devops/internal/store"
	"github.com/robfig/cron/v3"
)

type CronScheduler struct {
	cron   *cron.Cron
	store  *store.Store
	engine *Engine
	parser cron.Parser

	mu      sync.Mutex
	entries map[string]cron.EntryID
}

func NewCronScheduler(st *store.Store, eng *Engine) *CronScheduler {
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	c := cron.New(cron.WithParser(parser))
	return &CronScheduler{
		cron:    c,
		store:   st,
		engine:  eng,
		parser:  parser,
		entries: make(map[string]cron.EntryID),
	}
}

func (cs *CronScheduler) Start() error {
	jobs, err := cs.store.ListJobs()
	if err != nil {
		return err
	}
	for i := range jobs {
		if err := cs.SyncJob(&jobs[i]); err != nil {
			log.Printf("[cron] failed to schedule job %s (%s): %v", jobs[i].ID, jobs[i].Name, err)
		}
	}
	cs.cron.Start()
	return nil
}

func (cs *CronScheduler) Stop() {
	ctx := cs.cron.Stop()
	<-ctx.Done()
}

func (cs *CronScheduler) ValidateExpr(expr string) (bool, *time.Time, string) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return false, nil, "Cron 表达式不能为空"
	}
	sched, err := cs.parser.Parse(expr)
	if err != nil {
		return false, nil, err.Error()
	}
	next := sched.Next(time.Now())
	return true, &next, ""
}

func (cs *CronScheduler) NextRun(expr string) *time.Time {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil
	}
	sched, err := cs.parser.Parse(expr)
	if err != nil {
		return nil
	}
	t := sched.Next(time.Now())
	return &t
}

func (cs *CronScheduler) RemoveJob(jobID string) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	if id, ok := cs.entries[jobID]; ok {
		cs.cron.Remove(id)
		delete(cs.entries, jobID)
	}
}

func (cs *CronScheduler) SyncJob(job *model.Job) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	if oldID, ok := cs.entries[job.ID]; ok {
		cs.cron.Remove(oldID)
		delete(cs.entries, job.ID)
	}
	if !job.CronEnabled || strings.TrimSpace(job.CronExpr) == "" {
		return nil
	}
	jobID := job.ID
	expr := strings.TrimSpace(job.CronExpr)
	entryID, err := cs.cron.AddFunc(expr, func() {
		_, err := cs.engine.Start(jobID, TriggerOptions{
			TriggerType:   model.TriggerCron,
			TriggerSource: "cron:" + expr,
		})
		if err != nil {
			log.Printf("[cron] trigger job %s failed: %v", jobID, err)
		}
	})
	if err != nil {
		return err
	}
	cs.entries[jobID] = entryID
	return nil
}
