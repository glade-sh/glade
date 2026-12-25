// line coverage: d and w in pixels
float cov(float d,float w){return clamp(w*.5+.5-d,0.,1.);}
float ell(vec2 p,vec2 c,vec2 r){vec2 d=(p-c)/r;return exp(-dot(d,d));}
// ---- code on the ground. ARC holds, by angle: arc length from the near middle per unit ring number,
// the outline's normal distance per unit ring number, and the slant of the radius against the normal
vec3 arcAt(vec2 q){float x=atan(q.y,q.x)/6.283185307*1024.; float i=floor(x), k=x-i; int j=int(i);
 return mix(texelFetch(ARC,ivec2((j+2048)&1023,0),0).rgb,texelFetch(ARC,ivec2((j+2049)&1023,0),0).rgb,k);}
// (distance along the row, distance from it, positive outward), both in world units
vec2 along(vec2 q,float rs){vec3 a=arcAt(q); float ds=ring(q)-rs; return vec2(rs*a.x+ds*a.z, ds*a.y);}
// ---- the hand. Only the second program (TOUCH) has it, so the picture at rest is the same code as ever
#ifdef TOUCH
uniform vec4 SW,PC,RIP[4],SPAN[4]; uniform sampler2D LINE; vec2 Jx=vec2(0), Jy=vec2(0);   // swell: centre, strength, press; press centre; ripple: centre, age, strength
float gRow=0., gWave=0., gShade=0.;
// where the swell and the press take the ground point p
vec2 swell(vec2 p, bool lit){
 vec2 q=p; vec2 LD=normalize(vec2(.66,-.34));
 vec2 v=p-SW.xy; float x2=dot(v,v)/(SW_R*SW_R);
 if(SW.z>0. && x2<1.){ float w=1.-x2, w2=w*w;
  // contours round a rise: all move downhill together, and open a little around the hand
  q-=SW.z*(p/sqrt(dot(p,p)+.08)*(SW_SHIFT*w2*w) + v/SW_R*(SW_LENS/.238*w2*w));
  if(lit) gShade+=SW.z*dot(v/SW_R,LD)*w2*6./1.718; }
 v=p-PC.xy; x2=dot(v,v)/(PR_R*PR_R);
 if(SW.w>0. && x2<1.){ float w=1.-x2;
  q+=v/PR_R*(SW.w*PR_A/.238*w*w*w);
  if(lit) gShade-=SW.w*.7*dot(v/PR_R,LD)*w*w*6./1.718; }
 return q; }
// the waves passing through p: they add, as in water
vec2 ripple(vec2 p, bool lit){
 vec2 o=vec2(0); vec2 LD=normalize(vec2(.66,-.34));
 // small rings have no room for a sharp wave: it eases off toward the summit
 float room=mix(.35,1.,smoothstep(.2,.85,length(p)));
 for(int i=0;i<4;i++){
  float age=RIP[i].z; if(age<=0.) continue;
  vec2 v=p-RIP[i].xy; float r=length(v); vec2 dv=v/max(r,1e-4);
  float u=(RP_C*age-r)/RP_L;
  // a ripple is local: it has a reach, and dies away toward it
  if(u<=0. || r>=RP_R) continue;
  float near=1.-smoothstep(.5*RP_R,RP_R,r);
  float left=max(1.-age/RP_T,0.);
  if(lit){ // the row answers as the first crest passes it
   float since=(u-.3)*RP_L/RP_C;
   gRow=max(gRow,.2*near*smoothstep(-.08,.07,since)*(1.-smoothstep(.07,.45,since))*(1.-smoothstep(.6*RP_T,RP_T,age))*RIP[i].w);
   // the wave's own relief under the lamp: height all the way round, slope on the sides that face it
   float n=(RP_C*age-r)/RP_LL;
   if(n<2.8) gWave+=RIP[i].w*RP_G*near*pow(left,1.2)/(1.+.3*r)*smoothstep(0.,.5*RP_LL,r)*smoothstep(0.,.45,n)*(1.-smoothstep(1.5,2.8,n))
     *(.85*sin(6.2831853*n)+.35*cos(6.2831853*n)*dot(dv,LD)); }
  if(u>=2.6) continue;
  float env=RIP[i].w*near*pow(left,1.5)/(1.+.45*r)*smoothstep(0.,.8*RP_L,r);
  o+=dv*(RP_A*room*env*sin(6.2831853*u)*smoothstep(0.,.8,u)*(1.-smoothstep(1.,2.6,u))); }
 return o; }
vec2 warp(vec2 p, bool lit){ return swell(p,lit)-ripple(p,lit); }
// how the movement changes to the next pixel: read from the screen, so no second and third warp
#define DX dFdx(p-p0)
#define DY dFdy(p-p0)
#else
#define DX vec2(0)
#define DY vec2(0)
#endif
void main(){
 vec2 uv=gl_FragCoord.xy/R;
 float ph=step(A,.8), yt=1.-uv.y;
 float px=mix(clamp(R.y/800.,.9,2.6),R.x/390.*.9,ph);
 // the framing comes from the page's layout: see frame() in common.js
 float k=FR.x, cx=FR.y, yPeak=FR.z, PITCH=FR.w;
 float D=FOC/k, cs=cos(PITCH), sn=sin(PITCH);
 vec3 fwd=vec3(0,-sn,cs), up=vec3(0,cs,sn);
 vec3 C=vec3(0,H,0)-fwd*D;
 vec2 sc=vec2((uv.x-cx)*A, yPeak-yt);
 vec3 d=fwd*FOC+vec3(sc.x,0,0)+up*sc.y;
 // march the exact height field, then refine; no baked texture, so nothing to quantise
 float t0=(C.y-(H+.02))/-d.y, t1=(C.y+.05)/-d.y, dt=(t1-t0)/13., t=t0;
 for(int i=0;i<13;i++){ vec3 q=C+d*(t+dt); if(q.y<hgt(q.xz)) break; t+=dt; }
 float a=t,b=t+dt;
 for(int i=0;i<8;i++){ float m=.5*(a+b); vec3 q=C+d*m; if(q.y<hgt(q.xz)) b=m; else a=m; }
 t=.5*(a+b);
 vec2 p=(C+d*t).xz;
#ifdef TOUCH
 vec2 p0=p; p=warp(p0,true);
#else
#define p0 p
#endif
 float h=hgt(p), eh=.0015;
 vec2 gr=vec2(hgt(p+vec2(eh,0))-h,hgt(p+vec2(0,eh))-h)/eh;
 float s=ring(p), lv=level(p);
 // levels per pixel: step one pixel across the tangent plane, evaluate the level there
 vec3 nn=vec3(-gr.x,1.,-gr.y);
 float dn=min(dot(d,nn),-.05);
 vec3 ddx=vec3(1./R.y,0,0), ddy=up/R.y;
 vec3 ax=t*(ddx-d*dot(ddx,nn)/dn), ay=t*(ddy-d*dot(ddy,nn)/dn);
 float g=max(length(vec2(level(p+ax.xz+DX)-lv,level(p+ay.xz+DY)-lv)),1e-6);
 // only the lamp moves: a small slow round, leaning a little toward the pointer
 vec2 lamp=vec2(.30,-.66)+vec2(.07,.035)*vec2(sin(T*.08976),cos(T*.08976)-1.);
 vec2 psc=vec2((P.x-cx)*A, yPeak-P.y);
 vec3 pd=fwd*FOC+vec3(psc.x,0,0)+up*psc.y;
 lamp+=((C+pd*((C.y-.10)/-pd.y)).xz-lamp)*.07*K;
 float ld=length((p-lamp)*vec2(.88,1.));
 float e=1.-smoothstep(.62,1.72,ld);
 vec3 n=normalize(vec3(-gr.x,1.,-gr.y));
 vec3 L=normalize(vec3(.66,.42,-.34));                 // a low modelling light, right and a little in front
 float face=clamp((dot(n,L)-L.y)*2.0,-1.,1.);
 float back=clamp((dot(n,normalize(vec3(.30,.40,.86)))-.40)*2.4,0.,1.);
 // the glow's strength: 0 is the quiet picture. The terms stay, so the shading can be tuned in one place
 const float gw=0.;
 // ---- terraces: a lit lip inside each ring, a shadow under it, a broad highlight on the tread
 float u=fract((s-.31)/.23);
 float T0=smoothstep(.20,.30,s)*(1.-smoothstep(1.08,1.2,s));
 float aa=clamp(g/.23*.8,.002,.05);
 float under=exp(-u/.19)*smoothstep(0.,aa*2.,u)*T0;
 float lip=exp(-(1.-u)/.050)*(1.-smoothstep(1.-aa*2.,1.,u))*T0;
 float tread=smoothstep(.20,1.,u)*T0;
 vec2 dir=p/max(length(p),1e-4);
 float shoulder=pow(max(dot(dir,normalize(vec2(.80,-.55))),0.),4.);
 float sweep=shoulder+.45*pow(max(dot(dir,vec2(-.55,.83)),0.),6.);
 // ---- the rings, slices of one level function
 float v=(lv-.31)/.23, j=clamp(floor(v+.5),0.,3.);
 float di=abs(v-j)*.23/g;
 float gate=1.-smoothstep(1.08,1.14,s);
 float idx=cov(di,mix(mix(1.15,1.05,j/3.),2.1,gw)*px)*gate;
 float halo=(exp(-di/(4.5*px))*.6+exp(-di/(17.*px))*.4)*gate*smoothstep(.12,.22,s);
 // ---- between the rings: hairlines, which give way to rows of code on the near side
 // one contour to a terrace, and one at the summit: it carries the row
 int rk=s<.31?0:1+int(clamp(floor((s-.31)/.23),0.,2.));
 vec4 row=ROW[rk]; vec4 lab=LAB[rk];
 float onRing=s<.31?.31-s:abs(fract((s-.31)/.23+.5)-.5)*.23;
 float hair=cov(abs(s-row.w)/g,.95*px)*(1.-step(1.,s))*smoothstep(3.5,6.5,onRing/g/DPR);
 float code=0.; vec3 cls=vec3(0); float label=0.;
 if(TS.w>0. && s<1. && row.y>0. && dir.y<0.){
  float rs=row.w;
  vec2 c0=along(p,rs);
#ifdef TOUCH
  // the letters keep their shape and only ride the line: a column moves as the row's baseline does at its foot,
  // across the row only, averaged over about a letter
  // Under the hand the letters are not sampled through the moved ground. The page lays each row's baseline
  // out on the screen (LINE, by screen column: place along the row, baseline height, its angle, px to a unit,
  // and the rest slant), and the rest letter stands on it, moved and turned whole
  { float at=(gl_FragCoord.x-SPAN[rk].x)*SPAN[rk].y;
    c0=vec2(-9.,9.);
    if(at>=0. && at<254.999){ int i=int(at); float f=at-float(i);
     vec4 A_=mix(texelFetch(LINE,ivec2(i,rk*2),0),texelFetch(LINE,ivec2(i+1,rk*2),0),f);
     vec2 B_=mix(texelFetch(LINE,ivec2(i,rk*2+1),0).rg,texelFetch(LINE,ivec2(i+1,rk*2+1),0).rg,f);
     float sl=B_.x, hh=B_.y;   // the rest slant, and screen px to a unit of letter height
     float dy=gl_FragCoord.y-A_.y, ct=cos(A_.z), st=sin(A_.z), up_=dy*ct;
     c0=vec2(A_.x+dy*st/A_.w+up_*sl, -up_/hh);
     Jx=vec2(ct/A_.w-st*sl, st/hh); Jy=vec2(st/A_.w+ct*sl, -ct/hh); } }
#endif
  float x=c0.x-row.x;
  if(x>-GAP && x<row.y+GAP){
   hair=0.;
   vec2 size=vec2(TS.y,TS.z);
#ifdef TOUCH
   vec2 cx1=c0+Jx, cy1=c0+Jy;
#else
   vec2 cx1=along(p+ax.xz,rs), cy1=along(p+ay.xz,rs);
#endif
   // the slope under each row differs, so size the letters by how they will look: 1 wide to 1.08 tall
#ifdef TOUCH
   float asp=1./1.08;
#else
   float asp=clamp(length(vec2(cx1.x-c0.x,cy1.x-c0.x))/max(length(vec2(cx1.y-c0.y,cy1.y-c0.y)),1e-6),.7,1.9)/1.08;
#endif
   vec2 stretch=TS.x*vec2(1,asp);
   vec2 tc=vec2(TPAD,row.z)+vec2(x,c0.y)*stretch;
   vec2 gx=(cx1-c0)*stretch, gy=(cy1-c0)*stretch;
   if(x>0. && x<row.y && abs(c0.y*stretch.y)<TROW*.5){
    vec3 q=textureGrad(TXT,tc/size,gx*.62/size,gy*.62/size).rgb;
    code=clamp((q.r-.04)*1.16,0.,1.);
    float ty=min(q.g,q.b)/max(q.r,1e-3);
    cls=vec3(q.g/max(q.r,1e-3)-ty, q.b/max(q.r,1e-3)-ty, ty);     // keyword, string, type
    label=step(x,lab.x);
   }
  }
 }
 // under the pointer its whole row comes up
 float hot=lab.y;
#ifdef TOUCH
 hot=max(hot,gRow);
#endif
 float v3=(lv-1.12)/.15;
 float outer=cov(abs(fract(v3+.5)-.5)*.15/g,.95*px)*smoothstep(3.,7.,.15/g/px)*(1.-(1.-smoothstep(1.10,1.13,lv)));
 float rise=smoothstep(1.0,1.5,s);
 float vig=exp(-pow(max(length(p*vec2(.62,.80))-.95,0.)/1.0,2.));
 float M=1.-smoothstep(1.+.04*e,1.30+.85*e,s);                   // how much of this pixel is the hill
 // the glows ride with the hill
 vec2 scr=vec2((uv.x-cx)*A, yt-mix(yPeak-.728, yPeak-.60, WD));
 float spread=mix(mix(1.,1.7,ph),.82,WD), yc=mix(0.,.06,ph)*(1.-WD);
 vec3 tint=mix(CY,BL,smoothstep(.40,.70,s)); tint=mix(tint,VI,smoothstep(.66,1.02,s));
 // ======== night
 vec3 col=BASE;
 if(TH<.999){
  // the air behind: one wide, soft glow
  float air=mix(.50,1.,gw), wd_=mix(1.3,1.,gw);
  float wide=ell(scr,vec2(0,.655+yc),vec2(.50*A*spread,.225)*wd_);
  float core=ell(scr,vec2(0,.635+yc),vec2(.36*A*spread,.175)*wd_);
  vec3 bg=mix(BASE,DEEP,wide*mix(.85,1.,gw));
  bg=mix(bg,MID,core*.95*air);
  float fore=smoothstep(.2,-1.3,p.y+.22*p.x*p.x);
  vec3 ground=mix(bg,mix(BASE,DEEP,.55),fore*.8);
  ground+=MID*rise*clamp(rises(p)*(.10+.55*face),0.,.34)*air;
  ground*=1.-.22*rise*max(-face,0.)*rises(p);
  ground=mix(BASE,ground,mix(1.,vig,.75));
  // the hill itself: navy terraces, the relief carried by shade
  vec3 navy=vec3(.070,.104,.232);
  vec3 hill=mix(mix(BASE*.9,DEEP,.65),mix(navy,MID,gw),e*.62+.06);
  hill+=mix(MID,BL,.25)*tread*(.10+.40*sweep)*(.25+.75*e)*mix(.30,1.,gw);
  hill+=BL*max(face,0.)*e*mix(.075,.20,gw);
  hill*=1.-.36*max(-face,0.);
  hill*=1.-.70*under*(1.-(1.-e)*smoothstep(.90,.99,s));
  // the lips: satin, not neon
  vec3 sat=mix(vec3(.302,.400,.722),vec3(.416,.498,.816),smoothstep(.1,.6,e));
  sat=mix(sat,vec3(.561,.706,.918),smoothstep(.55,1.,e)*clamp(.35+shoulder+max(face,0.)*.5,0.,1.));
  sat=mix(sat,vec3(.55,.50,.86),smoothstep(.75,1.02,s)*.45);
  vec3 old=mix(tint,vec3(1),.18);
  hill=mix(hill,mix(sat,old,gw),lip*clamp(e*(.22+.42*max(face,0.)+.40*sweep),0.,.72)*mix(.34,1.,gw));
  hill+=vec3(.17,.21,.47)*lip*(1.-e)*.12*back;
  float pool=exp(-dot(p-vec2(.02,-.02),p-vec2(.02,-.02))/.040);
  hill=mix(hill,mix(vec3(.22,.32,.56),mix(CY,BL,.34)*.74,gw),pool*mix(.30,.82,gw));
  col=mix(ground,hill,M);
  vec3 cI=mix(vec3(.190,.252,.522),sat,smoothstep(.05,.55,e));
  cI=mix(cI,mix(tint,vec3(1),.2),gw*smoothstep(.40,.92,e));
  vec3 cH=mix(vec3(.165,.212,.440),vec3(.40,.50,.82),smoothstep(.1,1.,e));
  col=mix(col,cH,hair*(.34+.30*e));
  vec3 cO=mix(vec3(.170,.225,.455),mix(BL,VI,.5),smoothstep(.0,.9,e)*.6);
  col=mix(col,cO,outer*clamp(.18+.14*e+.12*rise*rises(p),0.,.5)*mix(.25,1.,vig)*(1.-.6*smoothstep(.7,2.0,p.y)));
  col+=BL*halo*e*e*(.07*shoulder+.20*gw)*(1.-idx);      // no bloom, but a trace on the front right shoulder
  col=mix(col,cI,idx);
  // code: as quiet as a hairline, one colour to a terrace; under the pointer it speaks up
  vec3 fam=rk<2?vec3(.28,.41,.60):rk<3?vec3(.30,.37,.65):vec3(.38,.33,.62);
  vec3 lit=vec3(.66,.73,.92);
  lit=mix(lit,vec3(.68,.61,.98),cls.x); lit=mix(lit,vec3(.64,.81,.72),cls.y); lit=mix(lit,vec3(.58,.80,.92),cls.z);
  vec3 rest=label>.5?vec3(.27,.35,.62):fam;
  float st=(label>.5?.70:.90)*mix(.86,1.,smoothstep(.2,.9,e));
  if(label>.5) lit=vec3(.55,.63,.86);
  col=mix(col,mix(rest,lit,hot),code*mix(st,1.,hot));
 }
 // ======== morning
 if(TH>0.){
  vec3 lt=mix(vec3(.063,.396,.490),vec3(.169,.333,.769),smoothstep(.40,.70,s));
  lt=mix(lt,vec3(.478,.247,.753),smoothstep(.66,1.02,s));
  float wide=ell(scr,vec2(0,.66+yc),vec2(.50*A*spread,.19)*1.2);
  float heart=ell(scr,vec2(0,.555+yc),vec2(.20*A*spread,.085)*1.2);
  vec3 bg=mix(BASE,vec3(.905,.915,.985),wide*mix(.75,1.,gw));
  bg=mix(bg,mix(vec3(.80,.78,.98),vec3(.76,.90,.985),ell(scr,vec2(.12,.56),vec2(.28*A,.12))),heart*mix(.4,.75,gw));
  vec3 ground=bg;
  float ri=rise*rises(p);
  ground=mix(ground,vec3(.70,.755,.90),clamp(ri*(max(-face,0.)*.55+.05),0.,.22));
  ground=mix(ground,vec3(1),clamp(ri*max(face,0.)*.9,0.,.6));
  ground=mix(BASE,ground,mix(1.,vig,.6));
  vec3 hill=mix(vec3(.918,.933,.982),vec3(.975,.98,1.),e*.7);
  hill=mix(hill,vec3(.66,.715,.885),clamp(max(-face,0.)*.62,0.,1.)*(.35+.65*e)*mix(.75,1.,gw));
  hill=mix(hill,vec3(1),clamp(max(face,0.)*.8+tread*sweep*.5,0.,1.));
  hill=mix(hill,vec3(.555,.615,.855),under*(.28+.34*e)*mix(.75,1.,gw));
  hill=mix(hill,vec3(1),lip*(.85));
  float pool=exp(-dot(p,p)/.040);
  hill=mix(hill,vec3(.72,.93,.975),pool*mix(.20,.75,gw));
  vec3 g2=mix(ground,hill,1.-smoothstep(1.02,1.62,s));
  float quiet=smoothstep(.05,.75,e);
  float ink=mix(.70,1.,gw);
  g2=mix(g2,lt,hair*(.18+.30*quiet)*ink);
  g2=mix(g2,lt,outer*clamp(.14+.13*e+.10*ri,0.,.42)*mix(.25,1.,vig)*(1.-.6*smoothstep(.7,2.0,p.y))*ink);
  g2=mix(g2,lt,halo*.08*quiet*gw*2.);
  g2=mix(g2,lt,idx*(.20+.78*quiet)*ink);
  vec3 lit=vec3(.11,.16,.36);
  lit=mix(lit,vec3(.36,.16,.66),cls.x); lit=mix(lit,vec3(.10,.39,.22),cls.y); lit=mix(lit,vec3(.04,.36,.47),cls.z);
  vec3 fam=mix(lt,vec3(.20,.27,.52),.25);
  float st=(label>.5?.40:.56)*mix(.9,1.08,quiet);
  if(label>.5) lit=vec3(.25,.31,.50);
  g2=mix(g2,mix(fam,lit,hot),code*mix(st,1.,hot));
  col=mix(col,g2,TH);
 }
 // the summit's one mark: a breakpoint where the debugger below stops; on the closing, a passed test
 if(MARK.w>0.){
  vec2 at=vec2(gl_FragCoord.x,R.y-gl_FragCoord.y);
  vec2 q=(at-MARK.xy)/MARK.z;
  if(MARK.w<1.5) col=mix(col,mix(vec3(1.,.624,.682),vec3(.659,.173,.271),TH),clamp((1.-length(q))*MARK.z+.5,0.,1.)*.72);
  else {
   vec2 a=q-vec2(-1.3,0.), ab=vec2(.9,.9); float d1=length(a-ab*clamp(dot(a,ab)/dot(ab,ab),0.,1.));
   vec2 b=q-vec2(-.4,.9), bc=vec2(1.8,-1.9); float d2=length(b-bc*clamp(dot(b,bc)/dot(bc,bc),0.,1.));
   col=mix(col,mix(vec3(.537,.898,.796),vec3(.086,.388,.286),TH),clamp((.32-min(d1,d2))*MARK.z+.5,0.,1.)*.85);
  }
 }
 #ifdef TOUCH
 // the light belongs to the ground: the swell's two sides and the wave's rings, in the hill's own blues
 { float sh=clamp(gShade,-1.,1.), wv=clamp(gWave,-1.,1.);
   vec3 night=col*(1.+.10*sh+max(wv,0.)*vec3(.17,.18,.19)-.15*max(-wv,0.))+max(wv,0.)*M*vec3(.004,.011,.028);
   // by day half as much, and the shade is cool, never grey
   vec3 day=mix(col,col*vec3(.86,.90,.985),clamp(.8*max(-sh,0.)+.6*max(-wv,0.),0.,1.));
   day+=min((1.-day)*(.6*max(sh,0.)+.6*max(wv,0.)),vec3(.04)+.03*max(wv,0.));
   col=mix(night,day,TH); }
#endif
 // the open ground under the words is only a whisper
 col=mix(col,BASE,WD*(1.-smoothstep(.43,.60,uv.x))*(1.-M)*mix(.83,.86,TH));
 col=mix(BASE,col,smoothstep(0.,1.,O));
 o=vec4(finish(col),1);
}
