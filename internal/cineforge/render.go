package cineforge

import (
 "context"
 "fmt"
 "math"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
)

const finalVideoName = "final.mp4"

// Render uses a single FFmpeg process at a time. Chunks are bounded in duration,
// and the original narration is added only during final assembly.
func Render(ctx context.Context,t Timeline,base,out string) error {
 if e:=t.Validate();e!=nil{return e}; if e:=CheckMediaTools();e!=nil{return e}; audio,e:=filepath.Abs(Resolve(base,t.Audio));if e!=nil{return e};d,e:=AudioDuration(ctx,audio);if e!=nil{return e};if math.Abs(d-t.AudioSeconds)>0.01{return fmt.Errorf("audio duration changed; regenerate timeline")}
 for _,s:=range t.Shots {if e=regular(Resolve(base,s.Image));e!=nil{return e}}
 out,e=filepath.Abs(out);if e!=nil{return e};if _,e=os.Lstat(out);!os.IsNotExist(e){return fmt.Errorf("output already exists or inaccessible: %s",out)};if filepath.Ext(out)!=".mp4"{return fmt.Errorf("output must end in .mp4")}
 dir,e:=os.MkdirTemp(filepath.Dir(out),".cineforge-");if e!=nil{return e};defer os.RemoveAll(dir)
 var list strings.Builder; i:=0;c:=t.Config
 for _,s:=range t.Shots{
  img,e:=filepath.Abs(Resolve(base,s.Image));if e!=nil{return e};for start:=s.StartFrame;start<s.EndFrame;{
   end:=min(start+c.ChunkSeconds*c.FPS,s.EndFrame);n:=end-start;name:=fmt.Sprintf("chunk-%06d.mp4",i);filter:=MotionFilter(c,s,start-s.StartFrame,n)
   args:=[]string{"-i",img,"-vf",filter,"-frames:v",fmt.Sprint(n),"-an","-c:v","libx264","-preset","fast","-crf",fmt.Sprint(c.CRF),"-pix_fmt","yuv420p","-threads",fmt.Sprint(c.Threads),name}
   if e=run(ctx,dir,args...);e!=nil{return fmt.Errorf("chunk %d: %w",i,e)};fmt.Fprintf(&list,"file '%s'\nduration %.9f\n",name,float64(n)/float64(c.FPS));i++;start=end;fmt.Fprintf(os.Stderr,"Rendered %d/%d frames\n",end,t.Frames)
  }
 }
 if e=os.WriteFile(filepath.Join(dir,"concat.txt"),[]byte(list.String()),0600);e!=nil{return e}
 args:=[]string{"-f","concat","-safe","1","-i","concat.txt","-i",audio,"-map","0:v:0","-map","1:a:0"}
 if len(t.Captions)>0 {if e=os.WriteFile(filepath.Join(dir,"captions.srt"),[]byte(SRT(t.Captions)),0600);e!=nil{return e};args=append(args,"-vf","setpts=N/FRAME_RATE/TB,subtitles=captions.srt:force_style='FontName=Noto Sans Devanagari,FontSize=20,Outline=2,Alignment=2,MarginV=24'","-c:v","libx264","-preset","fast","-crf",fmt.Sprint(c.CRF),"-pix_fmt","yuv420p")}else{args=append(args,"-c:v","copy")}
 args=append(args,"-af","apad","-c:a","aac","-b:a","160k","-threads",fmt.Sprint(c.Threads),"-t",fmt.Sprintf("%.9f",float64(t.Frames)/float64(c.FPS)),"-movflags","+faststart",finalVideoName)
 if e=run(ctx,dir,args...);e!=nil{return fmt.Errorf("final assembly: %w",e)};if e=validateOutput(ctx,filepath.Join(dir,finalVideoName),t);e!=nil{return e};return os.Link(filepath.Join(dir,finalVideoName),out)
}
func run(ctx context.Context,dir string,args ...string)error{
 prefix:=[]string{"-nostdin","-hide_banner","-loglevel","error","-y","-filter_threads","1","-filter_complex_threads","1"};cmd:=exec.CommandContext(ctx,FFmpegPath,append(prefix,args...)...);cmd.Dir=dir;cmd.Stderr=os.Stderr;return cmd.Run()
}
func MotionFilter(c Config,s Shot,offset,n int)string{
 // Zoompan processes exactly one still input frame. Global shot progress avoids
 // camera jumps at chunk boundaries. Scale with letterbox to preserve artwork.
 p:=fmt.Sprintf("min(1,(on+%d)/%d)",offset,max(1,s.EndFrame-s.StartFrame-1));z,x,y:="1","iw/2-iw/zoom/2","ih/2-ih/zoom/2"
 switch s.Motion{case "push-in":z="1+0.12*"+p;case "pull-out":z="1.12-0.12*"+p;case "pan-left":z="1.12";x="(iw-iw/zoom)*(1-"+p+")";case "pan-right":z="1.12";x="(iw-iw/zoom)*"+p}
 w,h:=c.Width*2,c.Height*2
 return fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:color=black,setsar=1,zoompan=z='%s':x='%s':y='%s':d=%d:s=%dx%d:fps=%d,setsar=1,format=yuv420p",w,h,w,h,z,x,y,n,c.Width,c.Height,c.FPS)
}
func SRT(cues []Cue)string{var b strings.Builder;for i,c:=range cues{fmt.Fprintf(&b,"%d\n%s --> %s\n%s\n\n",i+1,stamp(c.Start),stamp(c.End),strings.NewReplacer("\r"," ","\n"," ","<","&lt;",">","&gt;").Replace(c.Text))};return b.String()}
func stamp(s float64)string{m:=int(math.Round(s*1000));return fmt.Sprintf("%02d:%02d:%02d,%03d",m/3600000,(m/60000)%60,(m/1000)%60,m%1000)}
