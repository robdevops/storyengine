package objctest

import (
	"encoding/binary"
	"slices"
)

// An app written in Swift: functions with no name, which the linker lists
// by where they start; strings of two words; and what the compiler puts
// in the file for them.

// Func starts a function.
func (f *File) Func() *Code {
	c := &Code{f: f}
	c.At = c.pc()
	f.starts = append(f.starts, c.At)
	return c
}

// CallAt calls the app's function at address to.
func (c *Code) CallAt(to uint64) *Code {
	return c.Op(0x94000000 | uint32(int64(to-c.pc())>>2)&0x3ffffff) // bl
}

// Near is Address in one instruction, of an address not far off.
func (c *Code) Near(r uint32, at uint64) *Code {
	n := uint32(at - c.pc())
	return c.Op(0x10000000 | n&3<<29 | n>>2&0x7ffff<<5 | r) // adr
}

// Text sets registers r and r+1 to the string s: a short one's bytes, or
// where a longer one is.
func (c *Code) Text(r uint32, s string) *Code {
	num := func(r uint32, n uint64) {
		c.Num(r, uint32(n&0xffff))
		for i := uint32(1); i < 4; i++ {
			if h := uint32(n >> (16 * i) & 0xffff); h != 0 {
				c.Op(0xf2800000 | i<<21 | h<<5 | r) // movk
			}
		}
	}
	if len(s) < 16 {
		b := make([]byte, 16)
		copy(b, s)
		b[15] = 0xe0 | byte(len(s))
		num(r, binary.LittleEndian.Uint64(b))
		num(r+1, binary.LittleEndian.Uint64(b[8:]))
		return c
	}
	num(r, 0xd000<<48|uint64(len(s)))
	return c.Near(r+1, c.f.cstring(s)-32).Op(0xb2410000 | (r+1)<<5 | (r + 1)) // orr, 1<<63
}

// Link sets register r to the address of what the library's name is.
func (c *Code) Link(r uint32, name string) *Code {
	i := slices.Index(c.f.links, name)
	if i < 0 {
		i = len(c.f.links)
		c.f.links = append(c.f.links, name)
	}
	return c.Op(0x58000000 | uint32(linksAt+uint64(i)*8-c.pc())>>2&0x7ffff<<5 | r) // ldr
}

// Cases is the address of an array of names, that a string is looked up in.
func (f *File) Cases(names ...string) uint64 {
	at := tablesAt + uint64(len(f.tables))
	put(&f.tables, [2]uint64{}, uint64(len(names)), uint64(0))
	for _, n := range names {
		put(&f.tables, f.cstring(n), uint64(len(n)), uint64(2)) // its flags: ASCII
	}
	return at
}

// Table is the address of a table of how far each address of to is from
// base.
func (f *File) Table(base uint64, to ...uint64) uint64 {
	at := tablesAt + uint64(len(f.tables))
	for _, t := range to {
		put(&f.tables, int32(t-base))
	}
	return at
}

// The functions of libraries the garden's code calls.
const (
	seedCall     = "_$ss6HasherV5_seedABSi_tcfC"
	hashCall     = "_$sSS4hash4intoys6HasherVz_tF"
	finalizeCall = "_$ss6HasherV9_finalizeSiyF"
	compareCall  = "_$ss27_stringCompareWithSmolCheck__9expectingSbs11_StringGutsV_ADs01_G16ComparisonResultOtF"
	staticCall   = "_swift_initStaticObject"
	casesCall    = "_$ss21_findStringSwitchCase5cases6stringSiSays06StaticB0VG_SStF"
	describeCall = "_$ss23CustomStringConvertibleP11descriptionSSvgTj"
	bridgeCall   = "_$sSS10FoundationE19_bridgeToObjectiveCSo8NSStringCyF"
)

// Garden is an app written in Swift: its macro <<glow N>> adds N to the
// variable $light, or, if odd is set, calls a function the reader doesn't
// know too; and its row for the line "showpic" is the picture a.png if
// $won is 1, else b.
func Garden(odd bool) *File {
	f := &File{}
	find, get := f.dictionary()
	// whole is the whole number the short string x0, x1 is of.
	whole := f.Func().Op(0xd10043ff, 0xa90007e0, 0xd378ec29, 0x910003ea, 0x8b090149, 0xd2800000, 0x3940014c, 0x7100b59f, 0x54000041, 0x9100054a,
		0xeb09015f, 0x540000c0, 0x3840154b, 0x5100c16b, 0x5280014d, 0x9b0d2c00, 0x17fffffa, 0x7100b59f, 0x54000041, 0xcb0003e0, 0x910043ff, 0xd65f03c0).At
	// set makes it x2, x3.
	set := f.Func().Op(0xa9bc7bfd, 0xa90157f3, 0xa9025ff6, 0xf9001bf8, 0xaa0003f3, 0xaa0103f5, 0xaa0203f6, 0xaa0303f7, 0xf9400e98, 0xaa1803e2).
		CallAt(find).Op(0xf9401f09, 0x8b001129, 0xa9005d36, 0x370001c1, 0xf9401b09, 0x8b001129, 0xa9005533, 0xd346fc09, 0x8b090f09, 0xf940212a,
		0xd280002b, 0x9ac0216b, 0xaa0b014a, 0xf900212a, 0xf9400b09, 0x91000529, 0xf9000b09, 0xf9000e98, 0xf9401bf8, 0xa9425ff6, 0xa94157f3,
		0xa8c47bfd, 0xd65f03c0).At
	glow := f.Func().Op(0xa9bd7bfd, 0xa90153f3, 0xaa0003f3)
	if odd {
		glow.Call("_lights")
	}
	glow.Text(0, "$light").CallAt(get).Op(0xb4000061).CallAt(whole).Op(0x14000002, 0xd2800000, 0x8b130000, 0xf90013e0).
		Link(0, "_$sSiN").Link(1, "_$sSis23CustomStringConvertiblesWP").Op(0x910083f4).Call(describeCall).
		Op(0xaa0003e2, 0xaa0103e3, 0xf9400ff4).Text(0, "$light").CallAt(set).Op(0xa94153f3, 0xa8c37bfd, 0xd65f03c0)
	// word is the number of the macro called x0, x1.
	word := f.Func().Op(0xa9be7bfd, 0xa90157f3, 0xaa0003f3, 0xaa0103f5).Near(1, f.Cases("dim", "glow", "a macro of a long name")).Call(staticCall).
		Op(0xaa1303e1, 0xaa1503e2).Call(casesCall).Op(0xf1000c1f, 0x52800069, 0x1a893000, 0xa94157f3, 0xa8c27bfd, 0xd65f03c0).At
	// The macro called x0, x1 is run with the number x2, x3 is of.
	line := f.Func().Op(0xa9be7bfd, 0xa90157f3, 0xaa0203f3, 0xaa0303f5).CallAt(word).Op(0x7100081f, 0x540000e8, 0x92401c08)
	end := line.At + 13*4
	line.Near(9, f.Table(end, end, end+3*4, end)).Op(0x1000008a, 0xb8a8792b, 0x8b0b014a, 0xd61f0140, 0xa94157f3, 0xa8c27bfd, 0xd65f03c0,
		0xaa1303e0, 0xaa1503e1).CallAt(whole).CallAt(glow.At).Op(0x17fffff9)
	pick := f.Func().Op(0xa9bf7bfd).Text(0, "$won").CallAt(get).Op(0xb40001c1).Text(2, "1").Op(0x52800004).Call(compareCall).Op(0x36000100).
		Text(0, "a.png").Op(0xa8c17bfd, 0xd65f03c0).Text(0, "b").Op(0xa8c17bfd, 0xd65f03c0).At
	f.Func().Op(0xa9bf7bfd).Text(2, "showpic").Op(0x52800004).Call(compareCall).CallAt(pick).Call(bridgeCall).
		Op(0xaa0003e2).Send("imageNamed:").Op(0xaa0003e2).Send("setImage:").Op(0xa8c17bfd, 0xd65f03c0)
	return f
}

// dictionary writes the app's own code for a dictionary of strings by
// strings, and is where its two functions are.
func (f *File) dictionary() (find, get uint64) {
	// find is the place of the key x0, x1 in the dictionary x2, and in x1
	// whether it is there.
	find = f.Func().Op(0xa9b77bfd, 0xa90157f3, 0xa9025ff6, 0xf9001bf4, 0xaa0003f3, 0xaa0103f5, 0xaa0203f6, 0xf94016c0, 0x910103e8).
		Call(seedCall).Op(0x910103e0, 0xaa1303e1, 0xaa1503e2).Call(hashCall).Op(0x910103f4).Call(finalizeCall).
		Op(0xaa0003f7, 0x394082c9, 0x9280000a, 0x9ac9214a, 0x8a2a02f7, 0xd346fee9, 0x8b090ec9, 0xf9402129, 0x9ad72529, 0xd2800001, 0x36000189,
			0xf9401ac9, 0x8b171129, 0xa9400d22, 0xaa1303e0, 0xaa1503e1, 0x52800004).Call(compareCall).
		Op(0x52800021, 0x37000060, 0x910006f7, 0x17ffffec, 0xaa1703e0, 0xf9401bf4, 0xa9425ff6, 0xa94157f3, 0xa8c97bfd, 0xd65f03c0).At
	// get is the variable x0, x1 of the object x20's, or nothing.
	get = f.Func().Op(0xa9be7bfd, 0xf9000bf3, 0xf9400e93, 0xaa1303e2).CallAt(find).
		Op(0xf9401e69, 0x8b001129, 0x37000081, 0xd2800000, 0xd2800001, 0x14000002, 0xa9400520, 0xf9400bf3, 0xa8c27bfd, 0xd65f03c0).At
	return find, get
}

// Swift adds a method whose code is the function at address at.
func (f *File) Swift(class, name string, at uint64) {
	c := f.class(class)
	c.methods = append(c.methods, method{name, "v@:", at})
}

// Field adds a field to a class, far bytes in its objects, and is where
// the file says how far that is.
func (f *File) Field(class, name string, far uint32) uint64 {
	at := tablesAt + put(&f.tables, uint64(far))
	c := f.class(class)
	c.fields = append(c.fields, field{name, at})
	return at
}

// Load sets register r to what is at address at.
func (c *Code) Load(r uint32, at uint64) *Code {
	return c.Op(0x58000000 | uint32(at-c.pc())>>2&0x7ffff<<5 | r) // ldr
}

// Unless adds what body does, passed over if register r is 0.
func (c *Code) Unless(r uint32, body func()) *Code {
	at := len(c.f.text)
	c.Op(0)
	body()
	binary.LittleEndian.PutUint32(c.f.text[at:], 0xb4000000|uint32(len(c.f.text)-at)>>2<<5|r) // cbz
	return c
}

// Plan is an app written in Swift with two screens. Home's button, its
// field planButton, sends it openPlan:, which opens the screen called
// plan; the button is hidden until the passage until, if that is not "".
// Plan, of that name, shows in its views aliceView and bobView the
// pictures plan_alice_ and plan_bob_ with the place $alice and $bob is
// after, if it is set, and in titleView the app's text plan_title; or,
// if odd is set, calls a function the reader doesn't know too.
func Plan(until string, odd bool) *File {
	f := &File{}
	_, get := f.dictionary()
	const story, texts = tablesAt + 0x8000, tablesAt + 0x8008 // where the app keeps them once it runs
	const load, append_, bridge = "_swift_unknownObjectWeakLoadStrong", "_$sSS6appendyySSF", bridgeCall
	button := f.Field("Home", "planButton", 0x20)
	open := f.Func().Op(0xa9bf7bfd).Text(0, "plan").Call(bridge).Op(0xaa0003e2).Send("instantiateViewControllerWithIdentifier:").
		Op(0xa8c17bfd, 0xd65f03c0)
	f.Swift("Home", "openPlan:", open.At)
	if until != "" {
		f.Func().Op(0xa9bf7bfd).Load(20, story).Text(0, until).CallAt(get).Load(8, button).Op(0x8b080280).Call(load).
			Op(0x52800022).Send("setHidden:").Op(0xa8c17bfd, 0xd65f03c0)
	}
	show := f.Func().Op(0xa9bc7bfd, 0xa90153f3, 0xa9025bf5, 0xaa0003f3)
	if odd {
		show.Call("_lights")
	}
	for i, who := range []string{"alice", "bob"} {
		view := f.Field("Plan", who+"View", 0x20+8*uint32(i))
		show.Load(20, story).Text(0, "$"+who).CallAt(get).Unless(1, func() {
			show.Op(0xaa0003f5, 0xaa0103f6).Text(8, "plan_"+who+"_").Op(0xa90327e8, 0xaa1503e0, 0xaa1603e1, 0x9100c3f4).Call(append_).
				Op(0xa94307e0).Call(bridge).Op(0xaa0003e2).Send("imageNamed:").Op(0xaa0003f5).
				Load(8, view).Op(0x8b080260).Call(load).Op(0xaa1503e2).Send("setImage:")
		})
	}
	show.Load(20, texts).Text(0, "plan_title").CallAt(get).Unless(1, func() {
		show.Call(bridge).Op(0xaa0003f5).Load(8, f.Field("Plan", "titleView", 0x30)).Op(0x8b080260).Call(load).
			Op(0xaa1503e2).Send("setText:")
	})
	show.Op(0xa9425bf5, 0xa94153f3, 0xa8c47bfd, 0xd65f03c0)
	f.Swift("Plan", "viewDidLoad", show.At)
	return f
}
