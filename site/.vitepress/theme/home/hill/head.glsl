#version 300 es
precision highp float; precision highp sampler2D;
uniform vec2 R,P; uniform float T,O,K,N,TH,A,WD,GAP,TPAD,TROW,DPR;
uniform vec4 TS,ROW[4],LAB[4],MARK,FR; uniform sampler2D ARC,TXT;
uniform vec3 BASE,CY,BL,VI,DEEP,MID;
uniform sampler2D LOGO;
out vec4 o;
float hash(vec2 p){vec3 q=fract(vec3(p.xyx)*.1031);q+=dot(q,q.yzx+33.33);return fract((q.x+q.y)*q.z);}
vec2 g2(vec2 i){float a=6.2831853*hash(i+7.3);return vec2(cos(a),sin(a));}
float noise(vec2 p){vec2 i=floor(p),f=fract(p),u=f*f*f*(f*(f*6.-15.)+10.);
 return mix(mix(dot(g2(i),f),dot(g2(i+vec2(1,0)),f-vec2(1,0)),u.x),mix(dot(g2(i+vec2(0,1)),f-vec2(0,1)),dot(g2(i+1.),f-1.),u.x),u.y)*1.4;}
// the logo's own ring number: x is 1 on its outline, y is the same with rounded corners
vec2 rings(vec2 q){float x=atan(q.y,q.x)/6.283185307*1024.; float i=floor(x), k=x-i; int j=int(i);
 vec2 r=mix(texelFetch(LOGO,ivec2(j&1023,0),0).rg,texelFetch(LOGO,ivec2((j+1)&1023,0),0).rg,k);
 return length(q)/r;}
float ring(vec2 q){return rings(q).x;}
// fine grain from an integer hash (no repeat), then the fall into night; night=1 is exactly the base
float grain(uvec2 p){uint v=p.x*1597334677u^p.y*3812015801u; v^=v>>16; v*=2246822519u; v^=v>>13; v*=3266489917u; v^=v>>16; return float(v>>8)/16777215.;}
vec3 finish(vec3 c){
 uvec2 q=uvec2(gl_FragCoord.xy);
 c+=(grain(q)+grain(q+uvec2(7919u,104729u))-1.)*mix(.009,.0036,TH);
 c*=mix(vec3(1),vec3(.80,.87,1.),smoothstep(0.,.6,N)*(1.-TH)); // dimmed cyan would read green
 return mix(c,BASE,clamp(N,0.,1.));}
