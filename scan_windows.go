package main

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"
	"unicode"
)

type field struct{ name, value string }

func label(s string) string {
	var b strings.Builder
	for i, r := range s {
		if i > 0 && unicode.IsUpper(r) {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return strings.ReplaceAll(b.String(), "_", " ")
}

// flatten reads typed view models directly. Honor the public JSON field names
// and exclusions, but never serialize/copy the model through a JSON tree.
func flatten(value any) []field {
	var rows []field
	var add func(string, reflect.Value)
	add = func(path string, v reflect.Value) {
		if !v.IsValid() {
			rows = append(rows, field{path, "Unavailable"})
			return
		}
		if v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
			if v.IsNil() {
				rows = append(rows, field{path, "Unavailable"})
				return
			}
			add(path, v.Elem())
			return
		}
		if t, ok := v.Interface().(time.Time); ok {
			rows = append(rows, field{path, t.Format(time.RFC3339Nano)})
			return
		}
		switch v.Kind() {
		case reflect.Struct:
			t := v.Type()
			for i := 0; i < v.NumField(); i++ {
				f := t.Field(i)
				if !f.IsExported() {
					continue
				}
				tag := strings.Split(f.Tag.Get("json"), ",")[0]
				if tag == "-" || tag == "schema" || tag == "absent" {
					continue
				}
				if tag == "" {
					tag = f.Name
				}
				name := label(tag)
				if path != "" {
					name = path + " / " + name
				}
				add(name, v.Field(i))
			}
		case reflect.Map:
			keys := v.MapKeys()
			sort.Slice(keys, func(i, j int) bool { return fmt.Sprint(keys[i].Interface()) < fmt.Sprint(keys[j].Interface()) })
			for _, k := range keys {
				name := label(fmt.Sprint(k.Interface()))
				if name == "schema" || name == "absent" {
					continue
				}
				if path != "" {
					name = path + " / " + name
				}
				add(name, v.MapIndex(k))
			}
		case reflect.Slice, reflect.Array:
			if v.Len() == 0 {
				rows = append(rows, field{path, "None"})
			}
			for i := 0; i < v.Len(); i++ {
				add(fmt.Sprintf("%s %d", path, i+1), v.Index(i))
			}
		default:
			rows = append(rows, field{path, fmt.Sprint(v.Interface())})
		}
	}
	add("", reflect.ValueOf(value))
	return rows
}

const historyPageSize = 25

func pageBounds(page, total int) (int, int, int) {
	pages := (total + historyPageSize - 1) / historyPageSize
	if pages == 0 {
		pages = 1
	}
	if page < 0 {
		page = 0
	}
	if page >= pages {
		page = pages - 1
	}
	start := page * historyPageSize
	end := start + historyPageSize
	if end > total {
		end = total
	}
	return start, end, page
}
