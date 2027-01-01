package main

import (
	"encoding/json"
	"image"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestR042CoherenceConfiguration(t *testing.T) {
	if textureFPS != 30 || textureGrain != 2 {
		t.Fatal("physical cadence or sharp grain changed")
	}
	for level, p := range textureProfiles {
		if p.Refresh < .10 || p.Refresh > .14 {
			t.Errorf("%s refresh %.4f outside 10–14%%", level, p.Refresh)
		}
		life := 1000 / (textureFPS * p.Refresh)
		if life < 200 || life > 280 || math.IsNaN(life) {
			t.Errorf("%s redraw interval %.2fms", level, life)
		}
	}
}

// Actual displayed pixels, reverse traced with the exact private rigid
// transform. Disocclusion is counted; only out-of-canvas samples are omitted.
func textureTraceAgreement(a,b *image.Paletted,mask candidateFrame,previous,current textureMotion)([2]float64,[2]int){
	var matches,counts [2]int
	for y:=0;y<frameHeight;y++ {for x:=0;x<frameWidth;x++ {
		cx,cy:=float64(x/2*2+1),float64(y/2*2+1)
		owner:=textureOwner(mask,int(cx),int(cy))
		u,v:=current.material(owner,cx,cy);px,py:=previous.world(owner,u,v)
		ix,iy:=int(math.Floor(px)),int(math.Floor(py))
		if ix<0||ix>=frameWidth||iy<0||iy>=frameHeight {continue}
		k:=0;if owner>0{k=1};counts[k]++
		if a.ColorIndexAt(ix,iy)==b.ColorIndexAt(x,y){matches[k]++}
	}}
	var scores [2]float64;for k:=range scores {if counts[k]>0 {scores[k]=float64(matches[k])/float64(counts[k])}}
	return scores,counts
}

func TestR042CoherenceL7(t *testing.T){
	dir:=os.Getenv("EPOCHA_TEXTURE_L7_OUT");if dir==""{dir=t.TempDir()};if err:=os.MkdirAll(dir,0700);err!=nil{t.Fatal(err)}
	results:=map[string]any{};failed:=false
	for _,level:=range candidateLevels {for sample,answer:=range []string{"AC7DFQ","H4P7RG","MW9WMQ","G9RYPJ","H6J3K6","A3MAF9"}{
		flow,err:=newTextureFlow(answer,level,uint64(4201+sample));if err!=nil{t.Fatal(err)}
		before,_,err:=flow.next(t.Context());if err!=nil{t.Fatal(err)}
		minima,maxima:=[2]float64{1,1},[2]float64{}
		var total,matched [2]float64
		for frame:=1;frame<=90;frame++ {
			previous:=flow.motion;after,mask,err:=flow.next(t.Context());if err!=nil{t.Fatal(err)}
			scores,counts:=textureTraceAgreement(before,after,mask,previous,flow.motion)
			for k,v:=range scores {minima[k]=min(minima[k],v);maxima[k]=max(maxima[k],v);total[k]+=float64(counts[k]);matched[k]+=v*float64(counts[k]);if v<.78||v>.90 {failed=true}}
			before=after
		}
		name:=level+"-"+string(rune('0'+sample))
		results[name]=map[string]any{"background_min":minima[0],"background_max":maxima[0],"foreground_min":minima[1],"foreground_max":maxima[1],"background_pooled":matched[0]/total[0],"foreground_pooled":matched[1]/total[1]}
		t.Logf("%s bg %.5f..%.5f fg %.5f..%.5f",name,minima[0],maxima[0],minima[1],maxima[1])
	}}
	status:="PASS";if failed{status="FAIL"}
	raw,err:=json.MarshalIndent(map[string]any{"status":status,"pairs_per_sample":90,"samples":30,"dt_ms":1000./textureFPS,"lower_inclusive":.78,"upper_inclusive":.90,"occlusion":"included","results":results,"human_readability":"NOT_RUN"},"","  ");if err!=nil{t.Fatal(err)}
	if err=os.WriteFile(filepath.Join(dir,"l7.json"),raw,0600);err!=nil{t.Fatal(err)}
	if failed{t.Fatal("L7 true-output motion agreement outside 78–90%; delivery gate FAIL")}
}

func TestR042RigidMotionAndLifetime(t *testing.T){
	var motion textureMotion
	motion.step(1./30)
	minSpeed,maxSpeed:=math.Inf(1),0.
	for y:=0;y<frameHeight;y++ {for x:=0;x<frameWidth;x++ {v:=textureOmega*math.Hypot(float64(x)-132,float64(y)-textureCenterY);minSpeed=min(minSpeed,v);maxSpeed=max(maxSpeed,v)}}
	if minSpeed<60||maxSpeed>110{t.Fatal("background velocity",minSpeed,maxSpeed)}
	for layer:=0;layer<=letterCount;layer++ {
		x,y:=motion.material(layer,38.5,52.5);a,b:=motion.world(layer,x,y)
		if math.Hypot(a-38.5,b-52.5)>1e-10 {t.Fatal("nonrigid inverse")}
	}
	changed:=0;n:=0
	for y:=0;y<48;y++ {for x:=0;x<132;x++ {for frame:=1;frame<91;frame++ {if textureBit(42,0,x,y,frame)!=textureBit(42,0,x,y,frame-1){changed++};n++}}}
	t.Logf("background speed %.5f..%.5f px/s, observed material flip %.5f, renewal 13.333%%, renewal mean 250ms",minSpeed,maxSpeed,float64(changed)/float64(n))
	if r:=float64(changed)/float64(n);r<.06||r>.075 {t.Fatal("renewal flip rate",r)}
}

func TestR042TraceDiagnostic(t *testing.T){
	f,_:=newTextureFlow("AC7DFQ","hell",4201)
	a,am,_:=f.next(t.Context())
	for frame:=1;frame<=90;frame++ {
		prev:=f.motion;b,bm,_:=f.next(t.Context())
		var n,sameOwner,sameCell,match [2]int
		for y:=1;y<frameHeight;y+=2 {for x:=1;x<frameWidth;x+=2 {
			owner:=textureOwner(bm,x,y);k:=0;if owner>0{k=1}
			u,v:=f.motion.material(owner,float64(x),float64(y));px,py:=prev.world(owner,u,v)
			ix,iy:=int(math.Floor(px)),int(math.Floor(py));if ix<0||ix>=frameWidth||iy<0||iy>=frameHeight{continue}
			n[k]++;po:=textureOwner(am,ix/2*2+1,iy/2*2+1);if po==owner{sameOwner[k]++}
			pu,pv:=prev.material(owner,float64(ix/2*2+1),float64(iy/2*2+1))
			if math.Floor(pu/2)==math.Floor(u/2)&&math.Floor(pv/2)==math.Floor(v/2){sameCell[k]++}
			if a.ColorIndexAt(ix,iy)==b.ColorIndexAt(x,y){match[k]++}
		}}
		if frame%10==0||frame<3 {t.Log(frame,n,sameOwner,sameCell,match)}
		a,am=b,bm
	}
}
