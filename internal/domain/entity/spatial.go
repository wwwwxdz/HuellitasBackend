package entity

import (
	"context"
	"database/sql/driver"
	"encoding/hex"
	"encoding/binary"
	"fmt"
	"math"
	"regexp"
	"strconv"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Point representa un punto geográfico (WGS84 - 4326)
type Point struct {
	Lat float64
	Lng float64
}

// GormDataType retorna el tipo de dato para GORM
func (p Point) GormDataType() string {
	return "geography(Point, 4326)"
}

// GormValue implementa clause.Expression para permitir inserciones directas
func (p Point) GormValue(ctx context.Context, db *gorm.DB) clause.Expr {
	return clause.Expr{
		SQL:  "ST_GeogFromText(?)",
		Vars: []interface{}{fmt.Sprintf("POINT(%.15f %.15f)", p.Lng, p.Lat)},
	}
}

// Scan implementa sql.Scanner para leer desde la base de datos
func (p *Point) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		var err error
		data, err = hex.DecodeString(v)
		if err != nil {
			// Si no es hex, intentamos tratarlo como texto plano (WKT)
			re := regexp.MustCompile(`POINT\(([-\d.]+) ([-\d.]+)\)`)
			matches := re.FindStringSubmatch(v)
			if len(matches) == 3 {
				lng, _ := strconv.ParseFloat(matches[1], 64)
				lat, _ := strconv.ParseFloat(matches[2], 64)
				p.Lat = lat
				p.Lng = lng
				return nil
			}
			return fmt.Errorf("formato de texto Point no reconocido: %s", v)
		}
	default:
		return fmt.Errorf("tipo de dato no soportado para Point: %T", value)
	}

	if len(data) < 21 { // Min size for WKB Point with SRID
		return fmt.Errorf("data WKB demasiado corta")
	}

	// Muy simplificado: parsear WKB (Little Endian asumiendo PostGIS standard)
	// byte 0: endianness (1 = little)
	// bytes 1-4: type (01 00 00 20 = Point with SRID)
	// bytes 5-8: SRID (E6 10 00 00 = 4326)
	// bytes 9-16: Lng (double)
	// bytes 17-24: Lat (double)
	
	var byteOrder binary.ByteOrder = binary.LittleEndian
	if data[0] == 0 {
		byteOrder = binary.BigEndian
	}

	// Ignorar cabecera si es Point (5 bytes) o PointZ/PointSRID (9 bytes)
	// PostGIS geography suele venir con SRID
	offset := 5
	geomType := byteOrder.Uint32(data[1:5])
	if geomType&0x20000000 != 0 { // Has SRID
		offset = 9
	}

	p.Lng = math.Float64frombits(byteOrder.Uint64(data[offset : offset+8]))
	p.Lat = math.Float64frombits(byteOrder.Uint64(data[offset+8 : offset+16]))

	return nil
}

// Value implementa driver.Valuer para escribir en la base de datos
func (p Point) Value() (driver.Value, error) {
	return fmt.Sprintf("POINT(%.15f %.15f)", p.Lng, p.Lat), nil
}
