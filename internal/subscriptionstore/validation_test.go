package subscriptionstore

import "testing"

func TestValidateURL(t *testing.T) {
 cases:=[]struct{input string;valid bool}{
  {"https://example.invalid/list",true},
  {"http://example.invalid:8080/list",true},
  {"https://example.invalid/list?token=synthetic",true},
  {"",false},
  {"example.invalid/list",false},
  {"ftp://example.invalid/list",false},
  {"https:///list",false},
  {"https://user:pass@example.invalid/list",false},
  {"https://example.invalid/list#fragment",false},
  {"https://example.invalid:0/list",false},
  {"https://example.invalid:65536/list",false},
  {"https://example.invalid:/list",false},
  {"https://example.invalid:abc/list",false},
  {"https://example.invalid/a b",false},
  {"https://example.invalid/a\n",false},
  {"https://example.invalid/%zz",false},
 }
 for i,c:=range cases {
  if got:=ValidateURL(c.input)==nil;got!=c.valid {t.Errorf("case %d: valid=%v want=%v",i,got,c.valid)}
 }
}
