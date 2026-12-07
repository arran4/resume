// Prototype only: select a deterministic, renderer-neutral résumé document.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
)

type Bullet struct {
	Text string `json:"text"`
	Profiles []string `json:"profiles,omitempty"`
}
type Engagement struct {
	ID string `json:"id"`
	Organisation string `json:"organisation"`
	Title string `json:"title"`
	StartYear int `json:"start_year"`
	EndYear *int `json:"end_year"` // nil means ongoing
	Relationship string `json:"relationship"`
	Bullets []Bullet `json:"bullets"`
}
type Resume struct {
	Name string `json:"name"`
	Experience []Engagement `json:"experience"`
}

func selectResume(src Resume, profile string, asOf, years int) (Resume,error) {
	if profile == "" || asOf <= 0 || years < 0 {
		return Resume{},fmt.Errorf("profile, positive as-of year and nonnegative years required")
	}
	out := Resume{Name:src.Name, Experience:[]Engagement{}}
	seen := map[string]bool{}
	for _, e := range src.Experience {
		if e.ID == "" || seen[e.ID] || e.StartYear <= 0 || e.StartYear > asOf ||
			(e.EndYear != nil && (*e.EndYear < e.StartYear || *e.EndYear > asOf)) {
			return Resume{},fmt.Errorf("invalid or duplicate engagement %q",e.ID)
		}
		seen[e.ID] = true
		// Keep overlapping roles that ended during the inclusive year window.
		if years > 0 && e.EndYear != nil && *e.EndYear < asOf-years+1 {
			continue
		}
		copy := e
		copy.Bullets = []Bullet{}
		for _, b := range e.Bullets {
			if len(b.Profiles)==0 || profile=="all" || slices.Contains(b.Profiles,profile) {
				copy.Bullets=append(copy.Bullets,b)
			}
		}
		out.Experience=append(out.Experience,copy)
	}
	// Input order is author-controlled; no inferred chronology for concurrent work.
	return out,nil
}

func run(args []string, in io.Reader, out io.Writer) error {
	flags:=flag.NewFlagSet("resume-select",flag.ContinueOnError)
	profile:=flags.String("profile","general","general, backend, integration, fullstack, ai-engineering or all")
	asOf:=flags.Int("as-of-year",0,"explicit reference year (required)")
	years:=flags.Int("years",5,"inclusive years of experience; 0 = all")
	if err:=flags.Parse(args);err!=nil{return err}
	if !slices.Contains([]string{"general","backend","integration","fullstack","ai-engineering","all"},*profile) || flags.NArg()!=0 {
		return fmt.Errorf("unknown profile or extra positional arguments")
	}
	var src Resume
	dec:=json.NewDecoder(in)
	dec.DisallowUnknownFields()
	if err:=dec.Decode(&src);err!=nil{return err}
	var extra any
	if err:=dec.Decode(&extra);err!=io.EOF {return fmt.Errorf("expected exactly one JSON document")}
	selected,err:=selectResume(src,*profile,*asOf,*years)
	if err!=nil{return err}
	enc:=json.NewEncoder(out)
	enc.SetIndent("","  ")
	return enc.Encode(selected)
}

func main() {
	if err:=run(os.Args[1:],os.Stdin,os.Stdout);err!=nil{
		fmt.Fprintln(os.Stderr,err)
		os.Exit(1)
	}
}
