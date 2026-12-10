package vm

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"strings"

	nethtml "golang.org/x/net/html"
)

// Built-in platform image paths resolve against the offline bundle.
//
//go:embed pdf_assets/img/*.png pdf_assets/missing.png
var pdfAssets embed.FS

type pdfObject struct {
	num  int
	body []byte
}

type pdfImage struct {
	width, height          int
	pixels, alpha, palette []byte
	number, index          int
}

type pdfPlacedImage struct {
	resource      *pdfImage
	width, height float64
}

func (p *pdfStyledLayout) loadImage(node *nethtml.Node) {
	var path string
	for _, attr := range node.Attr {
		if attr.Key == "src" {
			path = attr.Val
			break
		}
	}
	var img *pdfImage
	if strings.HasPrefix(path, "/img/") && fs.ValidPath(path[1:]) {
		img = p.bundledImage("pdf_assets" + path)
	}
	if img == nil {
		img = p.bundledImage("pdf_assets/missing.png")
	}
	if img == nil {
		return
	}
	w := pdfNumericAttribute(node, "width", -1)
	h := pdfNumericAttribute(node, "height", -1)
	switch {
	case w < 0 && h >= 0:
		w = h * float64(img.width) / float64(img.height)
	case h < 0 && w >= 0:
		h = w * float64(img.height) / float64(img.width)
	}
	// A valid attribute can still scale its other axis past the PDF limit.
	// Use the intrinsic size when the requested size cannot be represented.
	if w < 0 || h < 0 || w > maxPDFCSSLength || h > maxPDFCSSLength {
		w, h = float64(img.width)*.75, float64(img.height)*.75
	}
	if w > maxPDFCSSLength || h > maxPDFCSSLength {
		return
	}
	p.nodes = append(p.nodes, node)
	p.imageNodes[node] = &pdfPlacedImage{resource: img, width: w, height: h}
}

func (p *pdfStyledLayout) bundledImage(path string) *pdfImage {
	if img := p.imagePaths[path]; img != nil {
		return img
	}
	img := readPDFImage(path)
	if img == nil {
		return nil
	}
	if p.imagePaths == nil {
		p.imagePaths = make(map[string]*pdfImage)
		p.imageNodes = make(map[*nethtml.Node]*pdfPlacedImage)
	}
	p.images = append(p.images, img)
	p.imagePaths[path] = img
	return img
}

func readPDFImage(path string) *pdfImage {
	data, err := pdfAssets.ReadFile(path)
	if err != nil {
		return nil
	}
	pixels, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	bounds := pixels.Bounds()
	img := &pdfImage{width: bounds.Dx(), height: bounds.Dy()}
	if indexed, ok := pixels.(*image.Paletted); ok && indexed.Opaque() {
		for _, entry := range indexed.Palette {
			c := color.NRGBAModel.Convert(entry).(color.NRGBA)
			img.palette = append(img.palette, c.R, c.G, c.B)
		}
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			start := indexed.PixOffset(bounds.Min.X, y)
			img.pixels = append(img.pixels, indexed.Pix[start:start+img.width]...)
		}
	} else {
		count := img.width * img.height
		img.pixels = make([]byte, 0, 3*count)
		img.alpha = make([]byte, 0, count)
		opaque := true
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				c := color.NRGBAModel.Convert(pixels.At(x, y)).(color.NRGBA)
				img.pixels = append(img.pixels, c.R, c.G, c.B)
				img.alpha = append(img.alpha, c.A)
				opaque = opaque && c.A == 255
			}
		}
		if opaque {
			img.alpha = nil
		}
	}
	return img
}

func (img *pdfImage) objects(first, index int) []pdfObject {
	var objects []pdfObject
	mask := ""
	appendStream := func(space string, pixels []byte) {
		data := pdfFlate(pixels, true)
		var b bytes.Buffer
		fmt.Fprintf(&b, "<</ColorSpace%s/Subtype/Image/Height %d/Filter/FlateDecode/Type/XObject/Width %d%s/Length %d/BitsPerComponent 8>>stream\n", space, img.height, img.width, mask, len(data))
		b.Write(data)
		b.WriteString("\nendstream")
		objects = append(objects, pdfObject{first + len(objects), b.Bytes()})
	}
	if len(img.alpha) != 0 {
		appendStream("/DeviceGray", img.alpha)
		mask = fmt.Sprintf("/SMask %d 0 R", first)
	}
	img.number, img.index = first+len(objects), index+len(objects)
	space := "/DeviceRGB"
	if len(img.palette) != 0 {
		space = fmt.Sprintf("[/Indexed/DeviceRGB %d(%s)]", len(img.palette)/3-1, pdfLiteral(string(img.palette)))
	}
	appendStream(space, img.pixels)
	return objects
}

func (p *pdfStyledLayout) imageResources(page int, styled map[[2]int][]pdfDrawRun) string {
	if len(p.images) == 0 {
		return ""
	}
	used := map[*pdfImage]bool{}
	for line := range p.pages[page] {
		for _, run := range styled[[2]int{page, line}] {
			if run.image != nil {
				used[run.image.resource] = true
			}
		}
	}
	if len(used) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("/XObject<<")
	for _, img := range p.images {
		if used[img] {
			fmt.Fprintf(&b, "/img%d %d 0 R", img.index, img.number)
			if len(img.alpha) != 0 {
				fmt.Fprintf(&b, "/img%d %d 0 R", img.index-1, img.number-1)
			}
		}
	}
	b.WriteString(">>")
	return b.String()
}
