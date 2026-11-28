package plans

// GuitarHub document schema constants (matching guitarhub-api strict.go).
const (
	docBodyMinX, docBodyMaxX = -60.01, -0.99
	docBodyMinZ, docBodyMaxZ = -26.01, 26.01
	docHeadMinX, docHeadMaxX = 30.49, 56.01
	docHeadMinZ, docHeadMaxZ = -10.01, 10.01

	docMaxOutlinePoints = 256
	docMaxSeats         = 12
	docMaxStops         = 16
	docMaxPlacements    = 48
	docMaxPrints        = 8
	docMaxName          = 255
	docMaxNotes         = 2000
)

type docPoint [2]float64

type ghDoc struct {
	Version    int      `json:"version"`
	Handedness string   `json:"handedness"`
	Body       *ghBody  `json:"body"`
	Neck       *ghNeck  `json:"neck"`
	Hardware   *ghHard  `json:"hardware"`
	Notes      *ghNotes `json:"notes"`
}

type ghBody struct {
	Shape        string     `json:"shape"`
	Outline      *ghOutline `json:"outline"`
	Print        *ghPrint   `json:"print"`
	Prints       []ghPrint  `json:"prints"`
	Wood         string     `json:"wood"`
	Binding      *bool      `json:"binding"`
	BindingColor string     `json:"bindingColor"`
	Finish       *ghFinish  `json:"finish"`
	Pickguard    *ghGuard   `json:"pickguard"`
}

type ghOutline struct {
	Points    []docPoint `json:"points"`
	Thickness float64    `json:"thickness"`
	Top       float64    `json:"top"`
	Edge      float64    `json:"edge"`
}

type ghPrint struct {
	Mode      string  `json:"mode"`
	Color     string  `json:"color"`
	X         float64 `json:"x"`
	Z         float64 `json:"z"`
	Width     float64 `json:"width"`
	Rotation  float64 `json:"rotation"`
	Opacity   float64 `json:"opacity"`
	ImageName string  `json:"imageName"`
	Fill      *bool   `json:"fill"`
	Back      *bool   `json:"back"`
	ID        string  `json:"id"`
	Hidden    *bool   `json:"hidden"`
	Feather   float64 `json:"feather"`
	Locked    *bool   `json:"locked"`
}

type ghFinish struct {
	Natural  *bool    `json:"natural"`
	Material string   `json:"material"`
	Paint    *ghPaint `json:"paint"`
}

type ghPaint struct {
	Mode     string   `json:"mode"`
	Plane    string   `json:"plane"`
	AngleDeg float64  `json:"angleDeg"`
	Power    float64  `json:"power"`
	Smooth   float64  `json:"smooth"`
	Stops    []ghStop `json:"stops"`
}

type ghStop struct {
	Pos   float64 `json:"pos"`
	Color string  `json:"color"`
}

type ghGuard struct {
	On      *bool      `json:"on"`
	Color   string     `json:"color"`
	Outline []docPoint `json:"outline"`
}

type ghNeck struct {
	Headstock        string       `json:"headstock"`
	Wood             string       `json:"wood"`
	Finish           string       `json:"finish"`
	Appearance       *ghFinish    `json:"appearance"`
	Binding          *bool        `json:"binding"`
	BindingColor     string       `json:"bindingColor"`
	HeadBinding      *bool        `json:"headBinding"`
	HeadBindingColor string       `json:"headBindingColor"`
	HeadPlate        *ghPlate     `json:"headPlate"`
	HeadstockOutline *ghHeadstock `json:"headstockOutline"`
	Scale            float64      `json:"scale"`
	Profile          *ghProfile   `json:"profile"`
	NutWidth         float64      `json:"nutWidth"`
	EndWidth         float64      `json:"endWidth"`
	Fretboard        *ghFretboard `json:"fretboard"`
}

type ghPlate struct {
	On      *bool      `json:"on"`
	Color   string     `json:"color"`
	Outline []docPoint `json:"outline"`
	Print   *ghPrint   `json:"print"`
}

type ghHeadstock struct {
	Points    []docPoint `json:"points"`
	Top       float64    `json:"top"`
	Thickness float64    `json:"thickness"`
	Seats     []docPoint `json:"seats"`
	Sides     []string   `json:"sides"`
}

type ghProfile struct {
	Depth1  float64 `json:"depth1"`
	Depth12 float64 `json:"depth12"`
	Shape   float64 `json:"shape"`
}

type ghFretboard struct {
	Wood   string   `json:"wood"`
	Finish string   `json:"finish"`
	Frets  float64  `json:"frets"`
	Radius float64  `json:"radius"`
	Inlay  *ghInlay `json:"inlay"`
}

type ghInlay struct {
	Preset          string        `json:"preset"`
	Layout          string        `json:"layout"`
	Color           string        `json:"color"`
	Material        string        `json:"material"`
	CustomImageName string        `json:"customImageName"`
	CustomMode      string        `json:"customMode"`
	Spanning        *ghSpanning   `json:"spanning"`
	Placements      []ghPlacement `json:"placements"`
	Mirror          *bool         `json:"mirror"`
}

type ghSpanning struct {
	FretStart float64 `json:"fretStart"`
	FretEnd   float64 `json:"fretEnd"`
	Scale     float64 `json:"scale"`
	OffsetX   float64 `json:"offsetX"`
	OffsetY   float64 `json:"offsetY"`
	Rotation  float64 `json:"rotation"`
	ColorMode string  `json:"colorMode"`
}

type ghPlacement struct {
	Fret     float64 `json:"fret"`
	OffsetX  float64 `json:"offsetX"`
	OffsetY  float64 `json:"offsetY"`
	Scale    float64 `json:"scale"`
	Rotation float64 `json:"rotation"`
}

type ghHard struct {
	Bridge        string    `json:"bridge"`
	Pickups       []string  `json:"pickups"`
	Tuner         string    `json:"tuner"`
	ActivePickups *bool     `json:"activePickups"`
	SecondTone    *bool     `json:"secondTone"`
	Colors        *ghColors `json:"colors"`
}

type ghColors struct {
	Metal       string `json:"metal"`
	Plastic     string `json:"plastic"`
	PickupMetal string `json:"pickupMetal"`
}

type ghNotes struct {
	Request        string `json:"request"`
	Reference1Name string `json:"reference1Name"`
	Reference2Name string `json:"reference2Name"`
}
