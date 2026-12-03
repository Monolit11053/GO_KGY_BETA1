package web

import "testing"

func TestValidDate(t *testing.T) {
 cases:=[]struct{input string;want bool}{
  {"2026-12-03",true},{"2024-02-29",true},{"2025-02-29",false},{"03.12.2026",false},{"",false},
 }
 for _,tc:=range cases{if got:=validDate(tc.input);got!=tc.want{t.Errorf("validDate(%q)=%v, want %v",tc.input,got,tc.want)}}
}
