package models
import("context";"testing";"strings")
func TestNetworkInstallDisabled(t *testing.T){e:=Install(context.Background(),t.TempDir(),"de",func(int){});if e==nil||!strings.Contains(e.Error(),"offline build"){t.Fatalf("expected offline error, got %v",e)}}
