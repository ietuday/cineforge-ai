package cineforge
import("context";"encoding/json";"fmt";"math";"os/exec";"strconv")
func validateOutput(ctx context.Context,path string,t Timeline)error{
 b,e:=exec.CommandContext(ctx,FFprobePath,"-v","error","-show_entries","stream=codec_type,width,height,nb_frames,duration","-of","json",path).Output();if e!=nil{return e};var p struct{Streams []struct{CodecType string `json:"codec_type"`;Width int;Height int;Frames string `json:"nb_frames"`;Duration string}};if e=json.Unmarshal(b,&p);e!=nil{return e};v,a:=false,false;want:=float64(t.Frames)/float64(t.Config.FPS);for _,s:=range p.Streams{d,e:=strconv.ParseFloat(s.Duration,64);if e!=nil||math.IsNaN(d)||math.IsInf(d,0)||math.Abs(d-want)>0.1{continue};switch s.CodecType{case "video":v=s.Width==t.Config.Width&&s.Height==t.Config.Height&&s.Frames==strconv.Itoa(t.Frames);case "audio":a=true}};if !v||!a{return fmt.Errorf("output validation failed: video frames/dimensions or audio duration mismatch")};return nil
}
