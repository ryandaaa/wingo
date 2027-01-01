package model

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

type UnitDef struct {
	Name, Symbol string
	Scale        float64
}
type UnitCategory struct {
	Name        string
	Units       []UnitDef
	Temperature bool
}

func linearUnit(name, symbol string, scale float64) UnitDef { return UnitDef{name, symbol, scale} }

var CalcUnitCategories = []UnitCategory{
	{Name: "Length", Units: []UnitDef{linearUnit("Meters", "m", 1), linearUnit("Centimeters", "cm", .01), linearUnit("Millimeters", "mm", .001), linearUnit("Kilometers", "km", 1000), linearUnit("Inches", "in", .0254), linearUnit("Feet", "ft", .3048), linearUnit("Yards", "yd", .9144), linearUnit("Miles", "mi", 1609.344)}},
	{Name: "Mass", Units: []UnitDef{linearUnit("Kilograms", "kg", 1), linearUnit("Grams", "g", .001), linearUnit("Milligrams", "mg", .000001), linearUnit("Metric tons", "t", 1000), linearUnit("Pounds", "lb", .45359237), linearUnit("Ounces", "oz", .028349523125)}},
	{Name: "Temperature", Temperature: true, Units: []UnitDef{{"Celsius", "°C", 1}, {"Fahrenheit", "°F", 5. / 9}, {"Kelvin", "K", 1}}},
	{Name: "Area", Units: []UnitDef{linearUnit("Square meters", "m²", 1), linearUnit("Square centimeters", "cm²", .0001), linearUnit("Square kilometers", "km²", 1e6), linearUnit("Square feet", "ft²", .09290304), linearUnit("Square inches", "in²", .00064516), linearUnit("Hectares", "ha", 10000), linearUnit("Acres", "ac", 4046.8564224)}},
	{Name: "Volume", Units: []UnitDef{linearUnit("Liters", "L", 1), linearUnit("Milliliters", "mL", .001), linearUnit("Cubic meters", "m³", 1000), linearUnit("US teaspoons", "tsp", .00492892159375), linearUnit("US fluid ounces", "fl oz", .0295735295625), linearUnit("US cups", "cup", .2365882365), linearUnit("US pints", "pt", .473176473), linearUnit("US gallons", "gal", 3.785411784), linearUnit("UK gallons", "gal UK", 4.54609)}},
	{Name: "Time", Units: []UnitDef{linearUnit("Seconds", "s", 1), linearUnit("Minutes", "min", 60), linearUnit("Hours", "h", 3600), linearUnit("Days", "d", 86400), linearUnit("Weeks", "wk", 604800), linearUnit("Milliseconds", "ms", .001)}},
	{Name: "Speed", Units: []UnitDef{linearUnit("Meters per second", "m/s", 1), linearUnit("Kilometers per hour", "km/h", 1./3.6), linearUnit("Miles per hour", "mph", .44704), linearUnit("Knots", "kn", 1852./3600)}},
	{Name: "Data", Units: []UnitDef{linearUnit("Bytes", "B", 1), linearUnit("Bits", "b", .125), linearUnit("Kilobytes", "kB", 1000), linearUnit("Megabytes", "MB", 1e6), linearUnit("Gigabytes", "GB", 1e9), linearUnit("Terabytes", "TB", 1e12), linearUnit("Kibibytes", "KiB", 1024), linearUnit("Mebibytes", "MiB", 1<<20), linearUnit("Gibibytes", "GiB", 1<<30), linearUnit("Tebibytes", "TiB", 1<<40)}},
	{Name: "Energy", Units: []UnitDef{linearUnit("Joules", "J", 1), linearUnit("Kilojoules", "kJ", 1000), linearUnit("Calories", "cal", 4.184), linearUnit("Kilocalories", "kcal", 4184), linearUnit("Watt-hours", "Wh", 3600), linearUnit("Kilowatt-hours", "kWh", 3.6e6), linearUnit("BTU", "BTU", 1055.05585262)}},
	{Name: "Power", Units: []UnitDef{linearUnit("Watts", "W", 1), linearUnit("Kilowatts", "kW", 1000), linearUnit("Horsepower", "hp", 745.6998715822702), linearUnit("Metric horsepower", "PS", 735.49875)}},
	{Name: "Pressure", Units: []UnitDef{linearUnit("Pascals", "Pa", 1), linearUnit("Kilopascals", "kPa", 1000), linearUnit("Hectopascals", "hPa", 100), linearUnit("Bar", "bar", 1e5), linearUnit("PSI", "psi", 6894.757293168361), linearUnit("Atmospheres", "atm", 101325), linearUnit("Millimeters mercury", "mmHg", 133.322387415)}},
	{Name: "Angle", Units: []UnitDef{linearUnit("Degrees", "°", 1), linearUnit("Radians", "rad", 180/math.Pi), linearUnit("Gradians", "gon", .9)}},
}

func ConvertUnit(value float64, category, from, to int) (float64, error) {
	if category < 0 || category >= len(CalcUnitCategories) || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, errors.New("Invalid conversion")
	}
	c := CalcUnitCategories[category]
	if from < 0 || from >= len(c.Units) || to < 0 || to >= len(c.Units) {
		return 0, errors.New("Choose units")
	}
	a, b := c.Units[from], c.Units[to]
	var result float64
	if c.Temperature {
		// Use the exact defining Celsius offsets directly instead of forming
		// Kelvin then subtracting it again; 32°F converts to zero, not roundoff.
		if (from == 0 && value < -273.15) || (from == 1 && value < -459.67) || (from == 2 && value < 0) {
			return 0, errors.New("Below absolute zero")
		}
		var celsius float64
		switch from {
		case 0:
			celsius = value
		case 1:
			celsius = (value - 32) * (5. / 9)
		case 2:
			celsius = value - 273.15
		default:
			return 0, errors.New("Choose temperature units")
		}
		if celsius < -273.15-1e-10 {
			return 0, errors.New("Below absolute zero")
		}
		if celsius < -273.15 {
			celsius = -273.15
		}
		if from == to {
			result = value
		} else {
			switch to {
			case 0:
				result = celsius
			case 1:
				result = celsius*(9./5) + 32
			case 2:
				result = celsius + 273.15
			default:
				return 0, errors.New("Choose temperature units")
			}
		}

	} else {
		result = value * (a.Scale / b.Scale)
	}
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return 0, errors.New("Result is not finite")
	}
	if result == 0 {
		return 0, nil
	}
	return result, nil
}

type CalcUnitState struct {
	Initialized        bool
	Category, From, To int
	Input              string
}

func (s *State) EnsureCalcUnits() {
	if !s.CalcUnits.Initialized {
		s.CalcUnits = CalcUnitState{Initialized: true, Category: 0, From: 0, To: 1, Input: "1"}
	}
}
func (s *State) CalcUnitCategory() UnitCategory {
	i := s.CalcUnits.Category
	if i < 0 || i >= len(CalcUnitCategories) {
		return CalcUnitCategories[0]
	}
	return CalcUnitCategories[i]
}
func (s *State) CalcUnitResult() (string, error) {
	u := s.CalcUnits
	n, e := Calculate(u.Input, !s.CalcRadians)
	if e != nil {
		return "", e
	}
	v, e := ConvertUnit(n, u.Category, u.From, u.To)
	if e != nil {
		return "", e
	}
	return strconv.FormatFloat(v, 'g', 13, 64), nil
}
func (s *State) CalcUnitKey(key string) bool {
	if !strings.HasPrefix(key, "unit:") {
		return false
	}
	if !s.CalcConverter {
		return true
	}
	s.EnsureCalcUnits()
	u := &s.CalcUnits
	if key == "unit:swap" {
		if result, e := s.CalcUnitResult(); e == nil {
			u.Input = result
		}
		u.From, u.To = u.To, u.From
		s.SetFocus("calc-unit")
		return true
	}
	if k, ok := strings.CutPrefix(key, "unit:category:"); ok {
		i, e := strconv.Atoi(k)
		if e == nil && i >= 0 && i < len(CalcUnitCategories) {
			u.Category = i
			u.From = 0
			u.To = 1
		}
		s.SetFocus("calc-unit")
		return true
	}
	for _, kind := range []string{"from", "to"} {
		if k, ok := strings.CutPrefix(key, "unit:"+kind+":"); ok {
			cat, item, found := strings.Cut(k, ":")
			ci, e1 := strconv.Atoi(cat)
			i, e2 := strconv.Atoi(item)
			if found && e1 == nil && e2 == nil && ci == u.Category && i >= 0 && i < len(s.CalcUnitCategory().Units) {
				if kind == "from" {
					u.From = i
				} else {
					u.To = i
				}
			}
			s.SetFocus("calc-unit")
			return true
		}
	}
	if k, ok := strings.CutPrefix(key, "unit:key:"); ok {
		if s.Focus != "calc-unit" {
			s.SetFocus("calc-unit")
		}
		switch k {
		case "ac":
			u.Input = ""
			s.SetFocus("calc-unit")
		case "back":
			s.Erase()
		case "sign":
			if u.Input == "" {
				u.Input = "-"
			} else if strings.HasPrefix(u.Input, "-") {
				u.Input = strings.TrimPrefix(u.Input, "-")
			} else {
				u.Input = "-(" + u.Input + ")"
			}
			s.SetFocus("calc-unit")
		default:
			if len(k) == 1 && strings.Contains("0123456789.", k) {
				s.ReplaceText(k)
			}
		}
	}
	return true
}
func (s *State) CalcUnitMenu(kind string, x, y float64) {
	if !s.CalcConverter || s.Window != "Calc" {
		return
	}
	s.EnsureCalcUnits()
	items := []MenuItem{}
	if kind == "category" {
		for i, c := range CalcUnitCategories {
			items = append(items, MenuItem{c.Name, "", "calc:unit:category:" + strconv.Itoa(i)})
		}
	} else if kind == "from" || kind == "to" {
		for i, u := range s.CalcUnitCategory().Units {
			items = append(items, MenuItem{u.Name + " (" + u.Symbol + ")", "", "calc:unit:" + kind + ":" + strconv.Itoa(s.CalcUnits.Category) + ":" + strconv.Itoa(i)})
		}
	}
	if len(items) > 0 {
		s.Menu = ContextMenu{X: x, Y: y, Items: items}
	}
}
