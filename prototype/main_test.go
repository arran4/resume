package main

import (
	"bytes"
	"strings"
	"testing"
)
func ptr(i int) *int { return &i }
func TestSelectResume(t *testing.T) {
	src:=Resume{Name:"Example",Experience:[]Engagement{
		{ID:"old",StartYear:2007,EndYear:ptr(2017)},
		{ID:"overlap",StartYear:2017,EndYear:ptr(2022),Bullets:[]Bullet{
			{Text:"shared"},{Text:"backend",Profiles:[]string{"backend"}},{Text:"other",Profiles:[]string{"fullstack"}},
		}},
		{ID:"ongoing",StartYear:2018},
	}}
	got,err:=selectResume(src,"backend",2026,5)
	if err!=nil {t.Fatal(err)}
	if len(got.Experience)!=2 || got.Experience[0].ID!="overlap" || got.Experience[1].ID!="ongoing" || len(got.Experience[0].Bullets)!=2 {
		t.Fatalf("unexpected selection: %+v",got)
	}
	all,err:=selectResume(src,"all",2026,0)
	if err!=nil || len(all.Experience)!=3 || len(all.Experience[1].Bullets)!=3 {t.Fatalf("all: %+v, %v",all,err)}
	if len(src.Experience[1].Bullets)!=3 {t.Fatal("mutated source")}
}
func TestInvalid(t *testing.T) {
	if _,err:=selectResume(Resume{Experience:[]Engagement{{ID:"bad",StartYear:2025,EndYear:ptr(2024)}}},"general",2026,5);err==nil{t.Fatal("invalid dates accepted")}
	var out bytes.Buffer
	if err:=run([]string{"-profile","typo","-as-of-year","2026"},strings.NewReader("{}"),&out);err==nil{t.Fatal("invalid profile accepted")}
	if err:=run([]string{"-as-of-year","2026"},strings.NewReader(`{"name":"Example"} {}`),&out);err==nil{t.Fatal("trailing JSON accepted")}
}
func TestDeterministic(t *testing.T) {
	var a,b bytes.Buffer
	for _,out:=range []*bytes.Buffer{&a,&b}{
		if err:=run([]string{"-as-of-year","2026"},strings.NewReader(`{"name":"Example","experience":[{"id":"one","start_year":2020}]}`),out);err!=nil{t.Fatal(err)}
	}
	if !bytes.Equal(a.Bytes(),b.Bytes()){t.Fatal("non-deterministic output")}
}
