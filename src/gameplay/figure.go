package gameplay

import (
	"log/slog"
	"math"
	"math/rand/v2"

	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine_entity_data/content_id"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering/loaders/kaiju_mesh"
)

// Figure moves the bones of a person. The model with the bones is a child of
// this object. The clips of the guard are Idle, Walk, Run, Raise, Aim, Shoot,
// Offer, Hold and Handed. Class D and scientists have Idle, Walk, Fall,
// Collapse, Lean, Startle and Retreat.
//
//kaiju:component game.Figure
type Figure struct {
	Mesh  content_id.Mesh `tip:"The mesh with the bones and clips, the same as that of the child."`
	Clip  string          `default:"Idle" tip:"What the figure does at the start."`
	Speed float32         `default:"1" tip:"Speed of the clips, 1 is as recorded."`
	Hold  bool            `tip:"Stop at the end of the clip instead of repeating it. A body on the ground needs this."`
	Blend float32         `default:"0.25" tip:"Seconds to change from one clip to the next."`

	state *FigureState
}

// FigureState is a running figure.
type FigureState struct {
	Pos  box3d.Vec3 // of the feet
	Yaw  float64    // degrees, looking like the player with the same angle
	Clip string

	place  *matrix.Transform
	model  *engine.Entity // has the bones, nil until it is drawn
	joints []kaiju_mesh.KaijuMeshJoint
	clips  map[string]*figureClip
	speed  float64 // of the running clip
	hold   bool
	time   float64
	pose   map[int]jointPose // now
	before map[int]jointPose // when the clip changed
	blend  float64           // seconds to change
	since  float64           // seconds since the change
	pace   float64           // metres per second, for WalkTo
	walked float64           // metres the legs still have to show
}

type figureClip struct {
	tracks  []kaiju_mesh.AnimationTrack
	seconds float64
	gait    []float64 // metres walked at even times, nil if the clip is no walk
}

// jointPose holds the place, turn and size of a joint, by AnimationPathType.
type jointPose map[kaiju_mesh.AnimationPathType]matrix.Vec4

var figures = map[*engine.Host]map[engine.EntityId]*FigureState{}

func (f *Figure) Start(ctx engine.Context) {
	host, t := ctx.Host, &ctx.Entity.Transform
	s := &FigureState{Pos: engine.PhysicsVector(t.WorldPosition()), Yaw: float64(t.WorldRotation().Y()), place: t, blend: float64(f.Blend), clips: map[string]*figureClip{}, pose: map[int]jointPose{}}
	f.state = s
	if figures[host] == nil {
		figures[host] = map[engine.EntityId]*FigureState{}
	}
	id := ctx.Entity.Id()
	figures[host][id] = s
	ctx.Entity.OnDestroy.Add(func() { delete(figures[host], id) })
	mesh, err := kaiju_mesh.ReadMesh(string(f.Mesh), host)
	if err != nil {
		slog.Error("cannot read the clips of a figure", "figure", ctx.Entity.Name(), "mesh", f.Mesh, "error", err)
		return
	}
	s.joints = mesh.Joints
	for i := range mesh.Animations {
		c := &figureClip{tracks: mesh.Animations[i].Tracks()}
		for _, frame := range mesh.Animations[i].Frames {
			c.seconds += float64(frame.Time)
		}
		if mesh.Animations[i].Name == "Walk" {
			c.gait = gait(c)
		}
		s.clips[mesh.Animations[i].Name] = c
	}
	s.Play(f.Clip, float64(f.Speed), f.Hold)
	if c := s.clips[f.Clip]; c != nil {
		s.time = rand.Float64() * c.seconds // so that two guards do not move alike
		if f.Hold {
			s.time = c.seconds
		}
	}
}

// Play changes to another clip. It does nothing if that already runs.
func (s *FigureState) Play(clip string, speed float64, hold bool) {
	if s.speed = speed; s.Clip == clip {
		return
	}
	if s.clips[clip] == nil {
		slog.Error("the figure has no such clip", "clip", clip)
		return
	}
	s.Clip, s.hold, s.time, s.since, s.before = clip, hold, 0, 0, s.pose
}

// left gives the seconds until a held clip has ended.
func (s *FigureState) left() float64 {
	c := s.clips[s.Clip]
	if c == nil || !s.hold || s.speed <= 0 {
		return 0
	}
	return max(0, c.seconds-s.time) / s.speed
}

// Stand moves the figure at once.
func (s *FigureState) Stand(at box3d.Vec3, yaw float64) {
	s.Pos, s.Yaw = at, yaw
	s.place.SetWorldPosition(engineVector(at))
	s.place.SetRotation(matrix.NewVec3(0, matrix.Float(yaw), 0))
}

// Face turns the figure towards a place, a few degrees at a time.
func (s *FigureState) Face(at box3d.Vec3, dt float64) {
	if yaw, ok := yawTo(s.Pos, at); ok {
		s.turn(yaw, dt)
	}
}

// yawTo is the direction from one place to another.
func yawTo(from, to box3d.Vec3) (float64, bool) {
	d := box3d.Sub(to, from)
	if math.Hypot(float64(d.X), float64(d.Z)) < .01 {
		return 0, false
	}
	return math.Atan2(-float64(d.X), -float64(d.Z)) * 180 / math.Pi, true
}

// turnTo goes the short way round, at most by step degrees.
func turnTo(from, to, step float64) float64 {
	return from + max(-step, min(step, math.Remainder(to-from, 360)))
}

// startUp is how fast somebody gets going and stops, in metres per second squared.
const startUp = 2.5

// WalkTo goes straight to a place and tells whether the figure is there.
func (s *FigureState) WalkTo(to box3d.Vec3, speed, dt float64) bool {
	left := float64(box3d.Length(box3d.Sub(to, s.Pos)))
	if left < .02 {
		return true
	}
	if s.Clip != "Walk" {
		s.pace = 0
	}
	s.pace = min(s.pace+startUp*dt, speed, math.Sqrt(2*startUp*left)+.05)
	step := min(s.pace*dt, left)
	s.Step(box3d.Add(s.Pos, box3d.MulSV(float32(step/left), box3d.Sub(to, s.Pos))), to, dt)
	return left-step < .02
}

// Step puts the figure a bit further on its way, however small, and turns it
// towards another place. The legs move as far as the figure does.
func (s *FigureState) Step(to, ahead box3d.Vec3, dt float64) {
	s.Play("Walk", 1, false)
	s.walked += float64(box3d.Length(box3d.Sub(to, s.Pos)))
	s.Pos = to
	yaw, ok := yawTo(s.Pos, ahead)
	if !ok {
		yaw = s.Yaw
	}
	s.turn(yaw, dt)
}

// turn follows a direction, slower towards the end.
func (s *FigureState) turn(yaw, dt float64) {
	off := math.Abs(math.Remainder(yaw-s.Yaw, 360))
	s.Stand(s.Pos, turnTo(s.Yaw, yaw, min(240, off*7+5)*dt))
}

func (f *Figure) LateUpdate(ctx engine.Context, dt matrix.Float) {
	s := f.state
	c := s.clips[s.Clip]
	if c == nil {
		return
	}
	if c.gait != nil {
		s.time, s.walked = c.after(s.time, s.walked), 0
	} else {
		s.time += float64(dt) * s.speed
	}
	s.since += float64(dt)
	s.pose = c.pose(s.time, s.hold)
	if s.since < s.blend && len(s.before) > 0 {
		part := s.since / s.blend
		s.pose = blendPoses(s.before, s.pose, matrix.Float(part*part*(3-2*part)))
	}
	if s.model == nil {
		if s.model = boned(ctx.Entity); s.model == nil {
			return
		}
		s.grow(ctx.Host)
	}
	skin := s.model.ShaderData().SkinningHeader()
	for id, p := range s.pose {
		if bone := skin.FindBone(int32(id)); bone != nil {
			p.apply(&bone.Transform)
		}
	}
}

// boned finds the object with the bones below another.
func boned(e *engine.Entity) *engine.Entity {
	if d := e.ShaderData(); d != nil && d.SkinningHeader() != nil {
		return e
	}
	for _, child := range e.Children {
		if found := boned(child); found != nil {
			return found
		}
	}
	return nil
}

// grow makes the bones of the drawn model.
func (s *FigureState) grow(host *engine.Host) {
	skin := s.model.ShaderData().SkinningHeader()
	if skin.HasBones() {
		return
	}
	ids := make([]int32, len(s.joints))
	for i, j := range s.joints {
		ids[i] = j.Id
	}
	skin.CreateBones(ids)
	for i, j := range s.joints {
		bone := skin.BoneByIndex(i)
		bone.Id, bone.Skin = j.Id, j.Skin
		bone.Transform.Initialize(host.WorkGroup())
		bone.Transform.SetLocalPosition(j.Position)
		bone.Transform.SetRotation(j.Rotation)
		bone.Transform.SetScale(j.Scale)
		bone.Transform.SetParent(&s.model.Transform) // no joint depends on another
	}
}

func (c *figureClip) pose(time float64, hold bool) map[int]jointPose {
	if hold {
		time = min(time, c.seconds)
	} else if c.seconds > 0 {
		time = math.Mod(time, c.seconds)
	}
	out := map[int]jointPose{}
	for _, t := range c.tracks {
		if out[t.NodeIndex] == nil {
			out[t.NodeIndex] = jointPose{}
		}
		out[t.NodeIndex][t.PathType] = t.Sample(time)
	}
	return out
}

func blendPoses(from, to map[int]jointPose, part matrix.Float) map[int]jointPose {
	out := make(map[int]jointPose, len(to))
	for id, p := range to {
		out[id] = jointPose{}
		for kind, b := range p {
			a, ok := from[id][kind]
			switch {
			case !ok:
			case kind == kaiju_mesh.AnimPathRotation:
				b = matrix.Vec4(matrix.QuaternionSlerp(matrix.Quaternion(a), matrix.Quaternion(b), part))
			default:
				for i := range b {
					b[i] = a[i] + (b[i]-a[i])*part
				}
			}
			out[id][kind] = b
		}
	}
	return out
}

func (p jointPose) apply(t *matrix.Transform) {
	for kind, v := range p {
		switch kind {
		case kaiju_mesh.AnimPathTranslation:
			t.SetLocalPosition(matrix.Vec3FromSlice(v[:]))
		case kaiju_mesh.AnimPathRotation:
			t.SetRotation(matrix.Quaternion(v).ToEuler())
		case kaiju_mesh.AnimPathScale:
			t.SetScale(matrix.Vec3FromSlice(v[:]))
		}
	}
}
