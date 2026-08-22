package service

import (
 "context"
 "example.com/microscopy-review-service/internal/audit"
 "example.com/microscopy-review-service/internal/metrics"
 "example.com/microscopy-review-service/internal/model"
 "example.com/microscopy-review-service/internal/store"
 "testing"
 "time"
)
func findingApp(t *testing.T) (*Application,*store.MemoryRepository) { t.Helper(); r:=store.NewMemoryRepository(); a:=NewApplication(r,audit.NewEventLog(),metrics.NewRegistry()); _,e:=a.RegisterSlide(context.Background(),model.Slide{ID:"s",Label:"L",Instrument:"i",CapturedAt:time.Now()}); if e!=nil{t.Fatal(e)}; _,e=a.OpenSession(context.Background(),model.ReviewSession{ID:"sess",SlideID:"s",Reviewer:"r"}); if e!=nil{t.Fatal(e)}; return a,r }
func TestInvalidFindingDoesNotPersist(t *testing.T) { a,r:=findingApp(t); _,e:=a.RecordFinding(context.Background(),"sess",model.Finding{ID:"f",Category:"bogus",Note:"bad category"}); if e!=model.ErrInvalid{t.Fatalf("want invalid, got %v",e)}; s,e:=r.GetSession("sess"); if e!=nil{t.Fatal(e)}; if len(s.Findings)!=0{t.Fatalf("invalid finding persisted: %#v",s.Findings)} }
func TestValidFindingWorkflowStillWorks(t *testing.T) { a,r:=findingApp(t); _,e:=a.AppendFrame(context.Background(),"sess",model.Frame{ID:"f1",Source:"scope",Quality:.8}); if e!=nil{t.Fatal(e)}; f,e:=a.RecordFinding(context.Background(),"sess",model.Finding{ID:"x",Category:"quality",Note:"blurred"}); if e!=nil||f.FrameSequence!=1{t.Fatalf("finding failed: %#v %v",f,e)}; s,_:=r.GetSession("sess"); if len(s.Findings)!=1{t.Fatal("missing finding")} }
