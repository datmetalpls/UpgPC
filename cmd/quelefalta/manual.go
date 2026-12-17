package main

import (
	"fmt"
	"quelefalta/internal/model"
	"reflect"
	"strconv"
	"strings"
)

func setManual(m *model.Manual, entry string) error {
	parts := strings.SplitN(entry, "=", 2)
	if len(parts) != 2 {
		return fmt.Errorf("se esperaba clave=valor")
	}
	k, v := parts[0], parts[1]
	if k == "m2" {
		p := strings.Split(v, ":")
		if len(p) != 5 {
			return fmt.Errorf("m2 requiere nombre:libre:clave:NVMe|SATA:2280")
		}
		free, e := parseBool(p[1])
		if e != nil {
			return e
		}
		length, e := strconv.Atoi(p[4])
		if e != nil {
			return e
		}
		m.M2Slots = append(m.M2Slots, model.M2Slot{Name: p[0], Free: free, Key: p[2], Protocols: strings.Split(p[3], "|"), MaxLength: length, Prov: model.UserProvided})
		return nil
	}
	val := reflect.ValueOf(m).Elem()
	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		if strings.Split(typ.Field(i).Tag.Get("json"), ",")[0] != k {
			continue
		}
		field := val.Field(i)
		switch field.Type() {
		case reflect.TypeOf(model.Str{}):
			field.Set(reflect.ValueOf(model.S(v, model.UserProvided, "manual")))
		case reflect.TypeOf(model.Num{}):
			n, e := strconv.ParseFloat(v, 64)
			if e != nil || n < 0 {
				return fmt.Errorf("valor inválido para %s", k)
			}
			field.Set(reflect.ValueOf(model.N(n, model.UserProvided, "manual")))
		case reflect.TypeOf(model.Bool{}):
			b, e := parseBool(v)
			if e != nil {
				return e
			}
			field.Set(reflect.ValueOf(model.B(b, model.UserProvided, "manual")))
		case reflect.TypeOf(""):
			field.SetString(v)
		default:
			return fmt.Errorf("clave no admitida: %s", k)
		}
		return nil
	}
	return fmt.Errorf("clave desconocida: %s", k)
}
func parseBool(v string) (bool, error) {
	switch strings.ToLower(v) {
	case "si", "sí", "true", "1":
		return true, nil
	case "no", "false", "0":
		return false, nil
	}
	return false, fmt.Errorf("valor booleano inválido: %s", v)
}
