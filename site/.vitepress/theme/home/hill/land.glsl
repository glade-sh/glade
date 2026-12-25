const float H=.27, FOC=3.2, PITCHN=.625, PITCHW=.820;   // hill height, long lens; ~36 degrees tall, ~47 wide
// the two side rises: wide screens put one far right and low, the other faint at lower left
#define R1 mix(vec2(-1.70,.04),vec2(-9.,0.),WD)
#define R2 mix(vec2(1.74,.34),vec2(1.62,-.78),WD)
// the two neighbouring rises, clear of the logo's rings
float rises(vec2 p){
 vec2 a=(p-R1)/vec2(.62,.70), b=(p-R2)/vec2(.66,.72);
 return mix(1.,.45,WD)*exp(-dot(a,a))+exp(-dot(b,b));}
float terrace(float s){
 float u=fract((s-.31)/.23);
 return smoothstep(0.,.40,u)*(1.-smoothstep(.40,1.,u))*smoothstep(.22,.31,s)*(1.-smoothstep(1.1,1.22,s));}
float hgt(vec2 p){
 float s=ring(p);
 return H*exp(-s*s/.46)-.016*terrace(s)+.15*rises(p)*smoothstep(1.05,1.5,s);}
// the one level function every contour is a slice of: the logo near the hill, rounder further out
float level(vec2 p){
 vec2 r=rings(p); float s=r.x;
 float w=sin((s-.31)*13.6591); w*=w;                    // the ripple dies on the four crests
 float base=mix(s,r.y,smoothstep(1.015,1.6,s))+.010*sin(atan(p.y,p.x)*3.+s*9.)*w*(1.-smoothstep(1.02,1.2,s));
 base+=.45*max(base-1.3,0.)*(base-1.3)/(base-.9+step(base,1.3));
 // smooth union with an oval bowl over each rise: clean rings that melt into the open ground
 vec2 a=(p-R1)/vec2(.70,.82), b=(p-R2-vec2(.06*(1.-WD),0))/vec2(.74,.84);
 float bowl=min(1.10+1.25*dot(a,a), 1.135+1.2*dot(b,b)), k=.28;
 float lo=min(base,bowl);
 return lo-k*log(exp((lo-base)/k)+exp((lo-bowl)/k))*smoothstep(1.02,1.22,s);}
