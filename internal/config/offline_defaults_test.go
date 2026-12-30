package config
import ("testing";"slices")
func TestOfflineDefaults(t *testing.T) { c,e:=Load(t.TempDir());if e!=nil||c.Lang!="ru"||c.Mode!=ModeNormal||!slices.Equal(c.Keys,[]uint16{55,58}){t.Fatalf("defaults: %+v %v",c,e)} }
