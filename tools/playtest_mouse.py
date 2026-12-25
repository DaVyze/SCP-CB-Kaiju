# Bewegt eine virtuelle Maus in der Testsitzung von playtest_mouse.sh und
# prüft den Blickwinkel. Spricht direkt mit KWins Schnittstelle fake_input.
import socket,struct,os,sys,time,subprocess,re
s=socket.socket(socket.AF_UNIX); s.connect(os.path.join(os.environ['XDG_RUNTIME_DIR'],os.environ['WAYLAND_DISPLAY']))
def st(t): b=t.encode()+b'\0'; return struct.pack('<I',len(b))+b+b'\0'*(-len(b)%4)
def rq(o,op,b=b''): s.sendall(struct.pack('<II',o,(8+len(b))<<16|op)+b)
rq(1,1,struct.pack('<I',2)); rq(1,0,struct.pack('<I',3)); buf=b''; reg={}; done=False
while not done:
    buf+=s.recv(65536)
    while len(buf)>=8:
        o,x=struct.unpack('<II',buf[:8]); n=x>>16
        if len(buf)<n: break
        b=buf[8:n]; buf=buf[n:]
        if o==2: 
            nm,l=struct.unpack('<II',b[:8]); reg[b[8:8+l-1].decode()]=nm
        if o==3: done=True
I='org_kde_kwin_fake_input'; rq(2,0,struct.pack('<I',reg[I])+st(I)+struct.pack('<II',4,4)); rq(4,0,st('test')+st('test'))
mv=lambda x,y: rq(4,1,struct.pack('<ii',int(x*256),int(y*256)))
btn=lambda b: rq(4,2,struct.pack('<II',272,b))
sh=lambda *c: subprocess.run(c,capture_output=True,text=True).stdout.strip()
def yaw(): 
    m=re.search(r'"yaw":([-\d.e]+)',sh('kaiju','eval','return kaiju.game.state().gameplay','--attach','--port',os.environ['AI_DRIVER_PORT'])); return round(float(m[1]),1) if m else None
mv(-3000,-3000); time.sleep(.1); mv(800,450); time.sleep(.4); btn(1); time.sleep(.1); btn(0); time.sleep(.5)
def key(k):
    for down in (1,0): rq(4,10,struct.pack('<II',k,down)); time.sleep(.1)
    time.sleep(.4)
def check(name,moves,want):
    for _ in range(60): mv(moves,0); time.sleep(.016)
    want*=float(os.environ['SPEED']); time.sleep(.3); got=yaw(); print(f'{name}: {got} Grad, erwartet {want}',flush=True)
    if got is None or abs(got-want)>.5: sys.exit(1)
check('300 px rechts',5,-30)
check('300 px links',-5,0)
key(1); check('Pause',5,0)
key(1); check('Weiter, 300 px rechts',5,-30)
print('MAUS OK')
