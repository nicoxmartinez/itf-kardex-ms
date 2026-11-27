package models

import (
	"encoding/json"
	"encoding/xml"
	"time"
)

type Producto struct {
	IDProducto         int64      `json:"id_producto" db:"id_producto"`
	Codigo             string     `json:"codigo" db:"codigo"`
	Detalle            string     `json:"detalle" db:"detalle"`
	Rubro              int32      `json:"rubro" db:"rubro"`
	FechaBaja          *time.Time `json:"fecha_baja,omitempty" db:"fecha_baja"`
	FechaAlta          time.Time  `json:"fecha_alta" db:"fecha_alta"`
	FechaActualizacion time.Time  `json:"fecha_actualizacion" db:"fecha_actualizacion"`
}

type Productos []Producto

func (p Producto) ToJSON() ([]byte, error) {
	return json.Marshal(p)
}

type ProductoIDoc struct {
	XMLName            xml.Name   `xml:"Producto"`
	IDProducto         int64      `xml:"IDProducto"`
	Codigo             string     `xml:"Codigo"`
	Detalle            string     `xml:"Detalle"`
	Rubro              int32      `xml:"Rubro"`
	FechaBaja          *time.Time `xml:"FechaBaja,omitempty"`
	FechaAlta          time.Time  `xml:"FechaAlta"`
	FechaActualizacion time.Time  `xml:"FechaActualizacion"`
}

type ProductosIDoc struct {
	XMLName   xml.Name       `xml:"Productos"`
	Productos []ProductoIDoc `xml:"Producto"`
}

func (p ProductoIDoc) ToXML() ([]byte, error) {
	return xml.Marshal(p)
}
