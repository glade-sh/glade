package dwgo

import (
	"maps"
	"mime"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

const (
	mimeModule      = "dw::module::Mime"
	multipartModule = "dw::module::Multipart"
)

func init() {
	projectBuiltinRegistry[mimeModule] = map[string]builtinSpec{"fromString": {1, 1, mimeFromString}}
	projectBuiltinRegistry[multipartModule] = map[string]builtinSpec{"field": {1, 4, multipartField}}
}

func dwObject(fields ...field) value     { return value{kind: "map", fields: fields} }
func dwEntry(name string, v value) field { return field{name: name, value: v} }

func mimeFromString(args []value) (value, error) {
	if args[0].kind != "string" {
		return value{}, gapf("Mime::fromString expects a String")
	}
	raw := args[0].text
	if !strings.Contains(raw, "/") {
		if len(raw) > evalMaxBytes-64 {
			return value{}, outputLimit()
		}
		msg := evalText("Unable to find a sub type in `" + raw + "`.")
		return dwObject(dwEntry("success", evalBool(false)), dwEntry("error", dwObject(dwEntry("message", msg)))), nil
	}
	if strings.Count(raw, ";") > maxNodes {
		return value{}, outputLimit()
	}
	media, parameters, err := mime.ParseMediaType(raw)
	if err != nil {
		return value{}, gapf("unsupported media type syntax")
	}
	typ, sub, ok := strings.Cut(media, "/")
	if !ok {
		return value{}, gapf("unsupported media subtype")
	}
	params := dwObject()
	for _, k := range slices.Sorted(maps.Keys(parameters)) {
		params.fields = append(params.fields, dwEntry(k, evalText(parameters[k])))
	}
	result := dwObject(dwEntry("type", evalText(typ)), dwEntry("subtype", evalText(sub)), dwEntry("parameters", params))
	return dwObject(dwEntry("success", evalBool(true)), dwEntry("result", result)), nil
}

func multipartField(args []value) (value, error) {
	var name, content, media, file value
	if len(args) == 1 && evalIsObject(args[0]) {
		for _, f := range args[0].fields {
			switch f.name {
			case "name":
				name = f.value
			case "value":
				content = f.value
			case "mime":
				media = f.value
			case "fileName":
				file = f.value
			default:
				return value{}, gapf("unsupported Multipart field option %s", f.name)
			}
		}
	} else if len(args) >= 2 {
		name, content = args[0], args[1]
		if len(args) > 2 {
			media = args[2]
		}
		if len(args) > 3 {
			file = args[3]
		}
	}
	if name.kind != "string" || content.kind == "" || (media.kind != "" && media.kind != "string") || (file.kind != "" && file.kind != "string") {
		return value{}, gapf("unsupported Multipart field arguments")
	}
	headers := dwObject()
	if media.kind != "" {
		headers.fields = append(headers.fields, dwEntry("Content-Type", media))
	}
	disp := dwObject(dwEntry("name", name))
	if file.kind != "" {
		disp.fields = append(disp.fields, dwEntry("filename", file))
	}
	headers.fields = append(headers.fields, dwEntry("Content-Disposition", disp))
	return dwObject(dwEntry("headers", headers), dwEntry("content", content)), nil
}

func parseURI(args []value) (value, error) {
	if args[0].kind != "string" {
		return value{}, gapf("parseURI requires a String")
	}
	raw := args[0].text
	u, err := url.Parse(raw)
	if err != nil || strings.ContainsAny(raw, " \r\n\t") || strings.HasSuffix(raw, "://") {
		return value{}, gapf("unsettled malformed URI")
	}
	if u.User != nil {
		return value{}, gapf("URI user information is unsupported")
	}
	result := dwObject(dwEntry("isValid", evalBool(true)), dwEntry("raw", args[0]))
	add := func(k string, v value) { result.fields = append(result.fields, dwEntry(k, v)) }
	if u.Host != "" {
		host := u.Hostname()
		if strings.Contains(host, ":") {
			host = "[" + host + "]"
		}
		add("host", evalText(host))
		add("authority", evalText(u.Host))
	}
	if u.Fragment != "" || strings.Contains(raw, "#") {
		add("fragment", evalText(u.Fragment))
	}
	if u.Opaque == "" {
		add("path", evalText(u.Path))
	}
	if u.Port() != "" {
		port, err := strconv.ParseInt(u.Port(), 10, 32)
		if err != nil {
			return value{}, gapf("unsupported URI port")
		}
		add("port", evalInteger(port))
	}
	if u.RawQuery != "" || u.ForceQuery {
		q, err := url.PathUnescape(u.RawQuery)
		if err != nil {
			return value{}, gapf("unsupported URI query")
		}
		add("query", evalText(q))
	}
	if u.Scheme != "" {
		add("scheme", evalText(u.Scheme))
	}
	add("isAbsolute", evalBool(u.IsAbs()))
	add("isOpaque", evalBool(u.Opaque != ""))
	return result, nil
}

func composeURI(args []value) (value, error) {
	parts, values := args[0], args[1]
	if !evalIsList(parts) || !evalIsList(values) || len(parts.items) != len(values.items)+1 {
		return value{}, gapf("compose requires one more string part than interpolations")
	}
	encode := urlEncoder("encodeURIComponent", "!'()*-._~")
	var out limitedOutput
	for i, part := range parts.items {
		if part.kind != "string" {
			return value{}, gapf("compose requires string parts")
		}
		if _, err := out.WriteString(part.text); err != nil {
			return value{}, err
		}
		if i < len(values.items) {
			encoded, err := encode(values.items[i : i+1])
			if err != nil {
				return value{}, err
			}
			if _, err := out.WriteString(encoded.text); err != nil {
				return value{}, err
			}
		}
	}
	return evalText(out.buf.String()), nil
}
