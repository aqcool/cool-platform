package captcha

import (
	"context"
	crand "crypto/rand"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math/big"
	"strconv"
	"strings"

	"github.com/golang/freetype/truetype"
	"github.com/mojocn/base64Captcha"
	"github.com/wenlng/go-captcha-assets/bindata/chars"
	"github.com/wenlng/go-captcha-assets/resources/fonts/fzshengsksjw"
	"github.com/wenlng/go-captcha-assets/resources/images"
	"github.com/wenlng/go-captcha-assets/resources/shapes"
	"github.com/wenlng/go-captcha-assets/resources/tiles"
	"github.com/wenlng/go-captcha/v2/base/option"
	"github.com/wenlng/go-captcha/v2/click"
	"github.com/wenlng/go-captcha/v2/rotate"
	"github.com/wenlng/go-captcha/v2/slide"
	"github.com/yitter/idgenerator-go/idgen"
)

// Reply 验证码响应
type Reply struct {
	Key            string
	Type           string
	Image          string
	Thumb          *string
	Height         *int32
	Width          *int32
	X              *int32
	Y              *int32
	Angle          *int32
	ThumbSize      *int32
	CanvasWidth    *int32
	CanvasHeight   *int32
	RequiredPoints *int32
}

// Repo 验证码存储接口
type Repo interface {
	Set(ctx context.Context, key string, value string) error
	Get(ctx context.Context, key string, clear bool) (string, error)
}

// Engine 验证码引擎
type Engine struct {
	repo        Repo
	bgColor     *color.RGBA
	fonts       []string
	count       int
	width       int
	height      int
	zhDict      string
	actionfonts *truetype.Font
	images      []image.Image
	shape       map[string]image.Image
}

// NewEngine 创建验证码引擎
func NewEngine(repo Repo) *Engine {
	fonts, err := fzshengsksjw.GetFont()
	if err != nil {
		panic(fmt.Sprintf("failed to get font: %v", err))
	}
	imges, err := images.GetImages()
	if err != nil {
		panic(fmt.Sprintf("failed to get images: %v", err))
	}
	shape, err := shapes.GetShapes()
	if err != nil {
		panic(fmt.Sprintf("failed to get shapes: %v", err))
	}

	return &Engine{
		repo:        repo,
		bgColor:     &color.RGBA{R: 254, G: 254, B: 254, A: 254},
		fonts:       []string{"ApothecaryFont.ttf", "DENNEthree-dee.ttf", "Flim-Flam.ttf", "RitaSmith.ttf", "actionj.ttf", "chromohv.ttf"},
		actionfonts: fonts,
		images:      imges,
		shape:       shape,
		count:       6,
		width:       240,
		height:      80,
		zhDict:      "的一是在不了有和人这中大为上个国我以要他时来用们生到作地于出就分对成会可主发年动同工也能下过子说产种面而方后多定行学法所民得经十三之进着等部度家电力里如水化高自二理起小物现实加量都两体制机当使点从业本去把性好应开它合还因由其些然前外天政四日那社义事平形相全表间样与关各重新线内数正心反你明看原又么利比或但质气第向道命此变条只没结解问意建月公无系军很情者最立代想已通并提直题党程展五果料象员革位入常文总次品式活设及管特件长求老头基资边流路级少图山统接知较将组见计别她手角期根论运农指几九区强放决西被干做必战先回则任取据处队南给色光门即保治北造百规热领七海口东导器压志世金增争济阶油思术极交受联什认六共权收证改清己美再采转更单风切打白教速花带安场身车例真务具万每目至达走积示议声报斗完类八离华名确才科张信马节话米整空元况今集温传土许步群广石记需段研界拉林律叫且究观越织装影算低持音众书布复容儿须际商非验连断深难近矿千周委素技备半办青省列习响约支般史感劳便团往酸历市克何除消构府称太准精值号率族维划选标写存候毛亲快效斯院查江型眼王按格养易置派层片始却专状育厂京识适属圆包火住调满县局照参红细引听该铁价严",
	}
}

// Generate 生成验证码
func (e *Engine) Generate(ctx context.Context, captchaType string) (*Reply, error) {
	types := []string{"digit", "string", "math", "chinese", "click", "chap_click", "slide", "slide_region", "rotate"}
	useType := strings.ToLower(strings.TrimSpace(captchaType))
	if useType == "" {
		n, err := crand.Int(crand.Reader, big.NewInt(int64(len(types))))
		if err != nil {
			useType = "string"
		} else {
			useType = types[n.Int64()]
		}
	}

	switch useType {
	case "digit":
		id, b64s, _, err := e.digitCaptcha(ctx)
		if err != nil {
			return nil, err
		}
		return &Reply{Key: id, Type: "digit", Image: b64s}, nil
	case "string":
		id, b64s, _, err := e.stringCaptcha(ctx)
		if err != nil {
			return nil, err
		}
		return &Reply{Key: id, Type: "string", Image: b64s}, nil
	case "math":
		id, b64s, _, err := e.mathCaptcha(ctx)
		if err != nil {
			return nil, err
		}
		return &Reply{Key: id, Type: "math", Image: b64s}, nil
	case "chinese":
		id, b64s, _, err := e.chineseCaptcha(ctx)
		if err != nil {
			return nil, err
		}
		return &Reply{Key: id, Type: "chinese", Image: b64s}, nil
	case "click":
		return e.textClickCaptcha(ctx)
	case "chap_click":
		return e.chapClickCaptcha(ctx)
	case "slide":
		return e.slideCaptcha(ctx)
	case "slide_region":
		return e.slideRegionCaptcha(ctx)
	case "rotate":
		return e.rotateCaptcha(ctx)
	default:
		id, b64s, _, err := e.stringCaptcha(ctx)
		if err != nil {
			return nil, err
		}
		return &Reply{Key: id, Type: "string", Image: b64s}, nil
	}
}

// Verify 验证验证码
func (e *Engine) Verify(ctx context.Context, captchaType, key, value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(captchaType)) {
	case "click", "chap_click":
		return e.checkClickData(ctx, value, key), nil
	case "slide", "slide_region":
		return e.checkSlideData(ctx, value, key), nil
	case "rotate":
		angle, _ := strconv.Atoi(value)
		return e.checkRotateData(ctx, angle, key), nil
	default:
		return e.verifyBasic(ctx, key, value), nil
	}
}

func (e *Engine) digitCaptcha(ctx context.Context) (id string, b64s string, answer string, err error) {
	store := NewStoreAdapter(ctx, e.repo)
	d := base64Captcha.NewDriverDigit(e.height, e.width, e.count, 0.7, 80)
	captcha := base64Captcha.NewCaptcha(d, store)
	id, b64s, answer, err = captcha.Generate()
	return
}

func (e *Engine) stringCaptcha(ctx context.Context) (id string, b64s string, answer string, err error) {
	store := NewStoreAdapter(ctx, e.repo)
	d := base64Captcha.NewDriverString(e.height, e.width, 12, 3, e.count,
		"qwertyupasdfghjkzxcvbnm23456789",
		e.bgColor, nil, e.fonts)
	captcha := base64Captcha.NewCaptcha(d, store)
	id, b64s, answer, err = captcha.Generate()
	return
}

func (e *Engine) mathCaptcha(ctx context.Context) (id string, b64s string, answer string, err error) {
	store := NewStoreAdapter(ctx, e.repo)
	d := base64Captcha.NewDriverMath(e.height, e.width, 12, 3, e.bgColor,
		nil, e.fonts)
	captcha := base64Captcha.NewCaptcha(d, store)
	id, b64s, answer, err = captcha.Generate()
	return
}

func (e *Engine) chineseCaptcha(ctx context.Context) (id string, b64s string, answer string, err error) {
	store := NewStoreAdapter(ctx, e.repo)
	d := base64Captcha.NewDriverChinese(e.height, e.width, 10, 4, e.count,
		e.zhDict, e.bgColor, nil,
		[]string{"wqy-microhei.ttc"})
	captcha := base64Captcha.NewCaptcha(d, store)
	id, b64s, answer, err = captcha.Generate()
	return
}

func (e *Engine) textClickCaptcha(ctx context.Context) (*Reply, error) {
	builder := click.NewBuilder(
		click.WithRangeLen(option.RangeVal{Min: 2, Max: 4}),
		click.WithDisabledRangeVerifyLen(true),
		click.WithRangeThumbColors([]string{
			"#1f55c4", "#780592", "#2f6b00", "#910000", "#864401", "#675901", "#016e5c",
		}),
		click.WithRangeColors([]string{
			"#fde98e", "#60c1ff", "#fcb08e", "#fb88ff", "#b4fed4", "#cbfaa9", "#78d6f8",
		}),
	)

	builder.SetResources(
		click.WithChars(chars.GetChineseChars()),
		click.WithFonts([]*truetype.Font{e.actionfonts}),
		click.WithBackgrounds(e.images),
	)
	captcha := builder.Make()
	captchaData, err := captcha.Generate()
	if err != nil {
		return nil, fmt.Errorf("failed to generate captcha: %w", err)
	}

	dotData := captchaData.GetData()
	if len(dotData) == 0 {
		return nil, fmt.Errorf("generated captcha contains no verification points")
	}
	dots, err := json.Marshal(dotData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal captcha data: %w", err)
	}
	master := captchaData.GetMasterImage()
	imageBase64, err := master.ToBase64()
	if err != nil {
		return nil, fmt.Errorf("failed to encode captcha master image: %w", err)
	}
	thumb := captchaData.GetThumbImage()
	thumbBase64, err := thumb.ToBase64()
	if err != nil {
		return nil, fmt.Errorf("failed to encode captcha thumb image: %w", err)
	}

	key := strconv.FormatInt(idgen.NextId(), 10)
	if err := e.repo.Set(ctx, key, string(dots)); err != nil {
		return nil, fmt.Errorf("failed to save captcha: %w", err)
	}
	canvasWidth, canvasHeight := captchaImageSize(master.Get())
	requiredPoints := int32(len(dotData))
	reply := &Reply{
		Key:            key,
		Type:           "click",
		Image:          imageBase64,
		Thumb:          &thumbBase64,
		CanvasWidth:    &canvasWidth,
		CanvasHeight:   &canvasHeight,
		RequiredPoints: &requiredPoints,
	}
	return reply, nil
}

func (e *Engine) chapClickCaptcha(ctx context.Context) (*Reply, error) {
	builder := click.NewBuilder(
		click.WithRangeLen(option.RangeVal{Min: 3, Max: 6}),
		click.WithRangeVerifyLen(option.RangeVal{Min: 2, Max: 3}),
		click.WithRangeThumbBgDistort(1),
		click.WithIsThumbNonDeformAbility(true),
	)

	builder.SetResources(
		click.WithShapes(e.shape),
		click.WithBackgrounds(e.images),
	)

	captcha := builder.MakeShape()
	captchaData, err := captcha.Generate()
	if err != nil {
		return nil, fmt.Errorf("failed to generate captcha: %w", err)
	}

	dotData := captchaData.GetData()
	if len(dotData) == 0 {
		return nil, fmt.Errorf("generated captcha contains no verification points")
	}
	dots, err := json.Marshal(dotData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal captcha data: %w", err)
	}
	master := captchaData.GetMasterImage()
	imageBase64, err := master.ToBase64()
	if err != nil {
		return nil, fmt.Errorf("failed to encode captcha master image: %w", err)
	}
	thumb := captchaData.GetThumbImage()
	thumbBase64, err := thumb.ToBase64()
	if err != nil {
		return nil, fmt.Errorf("failed to encode captcha thumb image: %w", err)
	}

	key := strconv.FormatInt(idgen.NextId(), 10)
	if err := e.repo.Set(ctx, key, string(dots)); err != nil {
		return nil, fmt.Errorf("failed to save captcha: %w", err)
	}
	canvasWidth, canvasHeight := captchaImageSize(master.Get())
	requiredPoints := int32(len(dotData))
	reply := &Reply{
		Key:            key,
		Type:           "chap_click",
		Image:          imageBase64,
		Thumb:          &thumbBase64,
		CanvasWidth:    &canvasWidth,
		CanvasHeight:   &canvasHeight,
		RequiredPoints: &requiredPoints,
	}
	return reply, nil
}

func (e *Engine) slideCaptcha(ctx context.Context) (*Reply, error) {
	builder := slide.NewBuilder(
		slide.WithGenGraphNumber(2),
		slide.WithEnableGraphVerticalRandom(true),
	)
	graphs, err := tiles.GetTiles()
	if err != nil {
		return nil, fmt.Errorf("failed to get tiles: %w", err)
	}
	var newGraphs = make([]*slide.GraphImage, 0, len(graphs))
	for i := range len(graphs) {
		graph := graphs[i]
		newGraphs = append(newGraphs, &slide.GraphImage{
			OverlayImage: graph.OverlayImage,
			MaskImage:    graph.MaskImage,
			ShadowImage:  graph.ShadowImage,
		})
	}
	builder.SetResources(
		slide.WithGraphImages(newGraphs),
		slide.WithBackgrounds(e.images),
	)
	captcha := builder.Make()
	captchaData, err := captcha.Generate()
	if err != nil {
		return nil, fmt.Errorf("failed to generate captcha: %w", err)
	}

	block := captchaData.GetData()
	if block == nil {
		return nil, fmt.Errorf("generated captcha contains no slide data")
	}
	blockStr, err := json.Marshal(block)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal captcha data: %w", err)
	}
	master := captchaData.GetMasterImage()
	imageBase64, err := master.ToBase64()
	if err != nil {
		return nil, fmt.Errorf("failed to encode captcha master image: %w", err)
	}
	tile := captchaData.GetTileImage()
	tileBase64, err := tile.ToBase64()
	if err != nil {
		return nil, fmt.Errorf("failed to encode captcha tile image: %w", err)
	}

	key := strconv.FormatInt(idgen.NextId(), 10)
	if err := e.repo.Set(ctx, key, string(blockStr)); err != nil {
		return nil, fmt.Errorf("failed to save captcha: %w", err)
	}
	canvasWidth, canvasHeight := captchaImageSize(master.Get())
	reply := &Reply{
		Key:          key,
		Type:         "slide",
		Image:        imageBase64,
		Thumb:        &tileBase64,
		CanvasWidth:  &canvasWidth,
		CanvasHeight: &canvasHeight,
	}
	h := int32(block.Height)
	w := int32(block.Width)
	x := int32(block.DX)
	y := int32(block.DY)
	reply.Height = &h
	reply.Width = &w
	reply.X = &x
	reply.Y = &y
	return reply, nil
}

func (e *Engine) slideRegionCaptcha(ctx context.Context) (*Reply, error) {
	builder := slide.NewBuilder(
		slide.WithGenGraphNumber(2),
		slide.WithEnableGraphVerticalRandom(true),
	)
	graphs, err := tiles.GetTiles()
	if err != nil {
		return nil, fmt.Errorf("failed to get tiles: %w", err)
	}
	var newGraphs = make([]*slide.GraphImage, 0, len(graphs))
	for i := range len(graphs) {
		graph := graphs[i]
		newGraphs = append(newGraphs, &slide.GraphImage{
			OverlayImage: graph.OverlayImage,
			MaskImage:    graph.MaskImage,
			ShadowImage:  graph.ShadowImage,
		})
	}

	builder.SetResources(
		slide.WithGraphImages(newGraphs),
		slide.WithBackgrounds(e.images),
	)

	captcha := builder.MakeDragDrop()
	captchaData, err := captcha.Generate()
	if err != nil {
		return nil, fmt.Errorf("failed to generate captcha: %w", err)
	}

	block := captchaData.GetData()
	if block == nil {
		return nil, fmt.Errorf("generated captcha contains no slide data")
	}
	blockStr, err := json.Marshal(block)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal captcha data: %w", err)
	}
	master := captchaData.GetMasterImage()
	imageBase64, err := master.ToBase64()
	if err != nil {
		return nil, fmt.Errorf("failed to encode captcha master image: %w", err)
	}
	tile := captchaData.GetTileImage()
	tileBase64, err := tile.ToBase64()
	if err != nil {
		return nil, fmt.Errorf("failed to encode captcha tile image: %w", err)
	}

	key := strconv.FormatInt(idgen.NextId(), 10)
	if err := e.repo.Set(ctx, key, string(blockStr)); err != nil {
		return nil, fmt.Errorf("failed to save captcha: %w", err)
	}
	canvasWidth, canvasHeight := captchaImageSize(master.Get())
	reply := &Reply{
		Key:          key,
		Type:         "slide_region",
		Image:        imageBase64,
		Thumb:        &tileBase64,
		CanvasWidth:  &canvasWidth,
		CanvasHeight: &canvasHeight,
	}
	h := int32(block.Height)
	w := int32(block.Width)
	x := int32(block.DX)
	y := int32(block.DY)
	reply.Height = &h
	reply.Width = &w
	reply.X = &x
	reply.Y = &y
	return reply, nil
}

func (e *Engine) rotateCaptcha(ctx context.Context) (*Reply, error) {
	builder := rotate.NewBuilder(rotate.WithRangeAnglePos([]option.RangeVal{
		{Min: 20, Max: 330},
	}))
	builder.SetResources(
		rotate.WithImages(e.images),
	)
	captcha := builder.Make()
	captData, err := captcha.Generate()
	if err != nil {
		return nil, fmt.Errorf("failed to generate captcha: %w", err)
	}

	block := captData.GetData()
	if block == nil {
		return nil, fmt.Errorf("generated captcha contains no rotate data")
	}
	blockStr, err := json.Marshal(block)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal captcha data: %w", err)
	}
	master := captData.GetMasterImage()
	imageBase64, err := master.ToBase64()
	if err != nil {
		return nil, fmt.Errorf("failed to encode captcha master image: %w", err)
	}
	thumb := captData.GetThumbImage()
	thumbBase64, err := thumb.ToBase64()
	if err != nil {
		return nil, fmt.Errorf("failed to encode captcha thumb image: %w", err)
	}

	key := strconv.FormatInt(idgen.NextId(), 10)
	if err := e.repo.Set(ctx, key, string(blockStr)); err != nil {
		return nil, fmt.Errorf("failed to save captcha: %w", err)
	}
	canvasWidth, canvasHeight := captchaImageSize(master.Get())
	reply := &Reply{
		Key:          key,
		Type:         "rotate",
		Image:        imageBase64,
		Thumb:        &thumbBase64,
		CanvasWidth:  &canvasWidth,
		CanvasHeight: &canvasHeight,
	}
	angle := int32(0)
	thumbSize := int32(block.Width)
	reply.Angle = &angle
	reply.ThumbSize = &thumbSize
	return reply, nil
}

func captchaImageSize(img image.Image) (int32, int32) {
	bounds := img.Bounds()
	return int32(bounds.Dx()), int32(bounds.Dy())
}

func (e *Engine) verifyBasic(ctx context.Context, key, value string) bool {
	if key == "" || value == "" {
		return false
	}
	v, err := e.repo.Get(ctx, key, true)
	if err != nil || v == "" {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(v), strings.TrimSpace(value))
}

func (e *Engine) checkRotateData(ctx context.Context, angle int, key string) bool {
	cacheDataByte, err := e.repo.Get(ctx, key, true)
	if err != nil || len(cacheDataByte) == 0 {
		return false
	}
	var block rotate.Block
	if err := json.Unmarshal([]byte(cacheDataByte), &block); err != nil {
		return false
	}
	return rotate.Validate(angle, block.Angle, 5)
}

func (e *Engine) checkClickData(ctx context.Context, dots string, key string) bool {
	if dots == "" || key == "" {
		return false
	}
	cacheDataByte, err := e.repo.Get(ctx, key, true)
	if err != nil || len(cacheDataByte) == 0 {
		return false
	}
	src := strings.Split(dots, ",")

	var dct map[int]*click.Dot
	if err := json.Unmarshal([]byte(cacheDataByte), &dct); err != nil {
		return false
	}

	if (len(dct) * 2) != len(src) {
		return false
	}
	for i := range len(dct) {
		dot := dct[i]
		if dot == nil {
			return false
		}
		x, errX := strconv.Atoi(strings.TrimSpace(src[i*2]))
		y, errY := strconv.Atoi(strings.TrimSpace(src[i*2+1]))
		if errX != nil || errY != nil || !click.Validate(x, y, dot.X, dot.Y, dot.Width, dot.Height, 3) {
			return false
		}
	}
	return true
}

func (e *Engine) checkSlideData(ctx context.Context, point string, key string) bool {
	if point == "" || key == "" {
		return false
	}
	cacheDataByte, err := e.repo.Get(ctx, key, true)
	if err != nil || len(cacheDataByte) == 0 {
		return false
	}
	src := strings.Split(point, ",")

	var dct *slide.Block
	if err := json.Unmarshal([]byte(cacheDataByte), &dct); err != nil {
		return false
	}

	if len(src) != 2 {
		return false
	}
	x, errX := strconv.Atoi(strings.TrimSpace(src[0]))
	y, errY := strconv.Atoi(strings.TrimSpace(src[1]))
	if errX != nil || errY != nil {
		return false
	}
	return slide.Validate(x, y, dct.X, dct.Y, 8)
}
