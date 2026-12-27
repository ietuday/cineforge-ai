package cineforge

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "math"
 "os"
 "os/exec"
 "path/filepath"
 "sort"
 "strconv"
 "strings"
)

type Config struct {
 Width int `json:"width"`
 Height int `json:"height"`
 FPS int `json:"fps"`
 ShotSeconds int `json:"shot_seconds"`
 ChunkSeconds int `json:"chunk_seconds"`
 Threads int `json:"threads"`
 CRF int `json:"crf"`
}
func DefaultConfig() Config { return Config{1280,720,24,8,10,1,20} }
func (c Config) Validate() error {
 if c.Width<320 || c.Width>1920 || c.Height<240 || c.Height>1920 || c.Width%2!=0 || c.Height%2!=0 || c.FPS<12 || c.FPS>30 || c.ShotSeconds<1 || c.ShotSeconds>60 || c.ChunkSeconds<1 || c.ChunkSeconds>30 || c.Threads<1 || c.Threads>4 || c.CRF<16 || c.CRF>30 {return errors.New("invalid render configuration; see configs/lite.json and README")}; return nil
}
type Cue struct { Start float64 `json:"start"`; End float64 `json:"end"`; Text string `json:"text"` }
type Transcript struct { Segments []Cue `json:"segments"` }
type Shot struct { Image string `json:"image"`; StartFrame int `json:"start_frame"`; EndFrame int `json:"end_frame"`; Motion string `json:"motion"` }
type Timeline struct { Version int `json:"version"`; Audio string `json:"audio"`; AudioSeconds float64 `json:"audio_seconds"`; Frames int `json:"frames"`; Config Config `json:"config"`; Shots []Shot `json:"shots"`; Captions []Cue `json:"captions,omitempty"` }
func LoadJSON(path string, target any) error {
 f,err:=os.Open(path); if err!=nil{return err}; defer f.Close(); d:=json.NewDecoder(f); d.DisallowUnknownFields(); if err=d.Decode(target);err!=nil{return err}; var extra any; if err=d.Decode(&extra);err!=io.EOF{return errors.New("expected exactly one JSON document")};return nil
}
func SaveJSON(path string,v any) error { b,e:=json.MarshalIndent(v,"","  ");if e!=nil{return e};return publishBytes(path,append(b,'\n')) }
func publishBytes(path string,b []byte) error { f,e:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0644);if e!=nil{return e};if _,e=f.Write(b);e!=nil{f.Close();os.Remove(path);return e};if e=f.Close();e!=nil{os.Remove(path)};return e }
func regular(path string) error {s,e:=os.Stat(path);if e!=nil{return e};if !s.Mode().IsRegular()||s.Size()==0{return fmt.Errorf("not a nonempty regular file: %s",path)};return nil}
func AudioDuration(ctx context.Context,path string)(float64,error){
 if e:=regular(path);e!=nil{return 0,e}; if e:=CheckMediaTools();e!=nil{return 0,e}; abs,e:=filepath.Abs(path);if e!=nil{return 0,e}
 out,e:=exec.CommandContext(ctx,FFprobePath,"-v","error","-select_streams","a:0","-show_entries","stream=duration:format=duration","-of","json",abs).Output();if e!=nil{return 0,fmt.Errorf("probe audio: %w",e)}
 var p struct{Streams []struct{Duration string};Format struct{Duration string}};if e=json.Unmarshal(out,&p);e!=nil{return 0,e};if len(p.Streams)==0{return 0,errors.New("no audio stream")};for _,s:=range []string{p.Streams[0].Duration,p.Format.Duration}{d,e:=strconv.ParseFloat(s,64);if e==nil&&!math.IsNaN(d)&&!math.IsInf(d,0)&&d>0&&d<=7200{return d,nil}};return 0,errors.New("audio duration must be greater than zero and at most two hours")
}
func Images(dir string)([]string,error){entries,e:=os.ReadDir(dir);if e!=nil{return nil,e};var paths []string;for _,f:=range entries {if f.IsDir(){continue};switch strings.ToLower(filepath.Ext(f.Name())){case ".png",".jpg",".jpeg",".webp": p:=filepath.Join(dir,f.Name());if e=regular(p);e!=nil{return nil,e};paths=append(paths,p)}};sort.Strings(paths);if len(paths)==0{return nil,errors.New("no supported images in folder")};return paths,nil}
func BuildTimeline(audio string,seconds float64,images []string,c Config,cues []Cue)(Timeline,error){
 t:=Timeline{Version:1,Audio:audio,AudioSeconds:seconds,Config:c,Captions:cues};if e:=c.Validate();e!=nil{return t,e};if math.IsNaN(seconds)||math.IsInf(seconds,0)||seconds<=0||seconds>7200||len(images)==0{return t,errors.New("invalid duration or empty images")};t.Frames=int(math.Ceil(seconds*float64(c.FPS))); step:=c.ShotSeconds*c.FPS
 // Include every supplied image where runtime permits; at least one frame per used image.
 if len(images)>1 {step=min(step,max(1,t.Frames/len(images)))}
 motions:=[]string{"push-in","pull-out","pan-left","pan-right"};for start,i:=0,0;start<t.Frames;start,i=start+step,i+1{t.Shots=append(t.Shots,Shot{images[i%len(images)],start,min(start+step,t.Frames),motions[i%len(motions)]})};return t,t.Validate()
}
func (t Timeline) Validate() error {
 if e:=t.Config.Validate();e!=nil{return e};if t.Version!=1||t.Audio==""||math.IsNaN(t.AudioSeconds)||math.IsInf(t.AudioSeconds,0)||t.AudioSeconds<=0||t.AudioSeconds>7200||t.Frames!=int(math.Ceil(t.AudioSeconds*float64(t.Config.FPS)))||len(t.Shots)==0{return errors.New("invalid timeline header")};prev:=0;for _,s:=range t.Shots{if s.Image==""||s.StartFrame!=prev||s.EndFrame<=s.StartFrame||s.EndFrame>t.Frames{return errors.New("shots must cover timeline exactly with no gaps or overlaps")};switch s.Motion{case "push-in","pull-out","pan-left","pan-right","static":default:return fmt.Errorf("unsupported motion %q",s.Motion)};prev=s.EndFrame};if prev!=t.Frames{return errors.New("incomplete timeline")};last:=0.0;for _,c:=range t.Captions{if math.IsNaN(c.Start)||math.IsNaN(c.End)||math.IsInf(c.Start,0)||math.IsInf(c.End,0)||c.Start<last||c.End<=c.Start||c.End>t.AudioSeconds+0.001||strings.TrimSpace(c.Text)==""||strings.ContainsRune(c.Text,0){return errors.New("invalid or overlapping caption cues")};last=c.End};return nil
}
func Resolve(base,path string) string {if filepath.IsAbs(path){return path};return filepath.Join(base,path)}
func Relative(base,path string)(string,error){a,e:=filepath.Abs(path);if e!=nil{return "",e};b,e:=filepath.Abs(base);if e!=nil{return "",e};return filepath.Rel(b,a)}
