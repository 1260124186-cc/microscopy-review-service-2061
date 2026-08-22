package httpapi

import (
 "bytes"
 "context"
 "encoding/json"
 "example.com/microscopy-review-service/internal/audit"
 "example.com/microscopy-review-service/internal/metrics"
 "example.com/microscopy-review-service/internal/model"
 "example.com/microscopy-review-service/internal/service"
 "example.com/microscopy-review-service/internal/store"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)
func httpFindingApp(t *testing.T) (*service.Application,http.Handler) { t.Helper(); r:=store.NewMemoryRepository(); a:=service.NewApplication(r,audit.NewEventLog(),metrics.NewRegistry()); _,e:=a.RegisterSlide(context.Background(),model.Slide{ID:"s",Label:"L",Instrument:"i",CapturedAt:time.Now()}); if e!=nil{t.Fatal(e)}; _,e=a.OpenSession(context.Background(),model.ReviewSession{ID:"sess",SlideID:"s",Reviewer:"r"}); if e!=nil{t.Fatal(e)}; return a,NewRouter(a,metrics.NewRegistry()) }
func TestHTTPRejectsUnsupportedFindingCategory(t *testing.T) { _,h:=httpFindingApp(t); b,_:=json.Marshal(map[string]string{"id":"f","category":"bogus","note":"bad category"}); req:=httptest.NewRequest(http.MethodPost,"/sessions/sess/findings",bytes.NewReader(b)); req.Header.Set("Content-Type","application/json"); rr:=httptest.NewRecorder(); h.ServeHTTP(rr,req); if rr.Code!=http.StatusBadRequest{t.Fatalf("want 400 got %d body %s",rr.Code,rr.Body.String())} }
func TestFinalizedFindingStillClosed(t *testing.T) { a,h:=httpFindingApp(t); _,e:=a.AppendFrame(context.Background(),"sess",model.Frame{ID:"f1",Source:"scope",Quality:.8}); if e!=nil{t.Fatal(e)}; if _,e=a.FinalizeSession(context.Background(),"sess");e!=nil{t.Fatal(e)}; b,_:=json.Marshal(map[string]string{"id":"f","category":"quality","note":"late"}); req:=httptest.NewRequest(http.MethodPost,"/sessions/sess/findings",bytes.NewReader(b)); rr:=httptest.NewRecorder(); h.ServeHTTP(rr,req); if rr.Code!=http.StatusConflict{t.Fatalf("want 409 got %d",rr.Code)} }
