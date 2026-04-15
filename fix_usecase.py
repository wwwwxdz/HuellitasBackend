import sys
import os

path = r'a:\Descargas\Huellitas\internal\application\usecase\mascota_usecase.go'
with open(path, 'r', encoding='utf-8') as f:
    content = f.read()

if 'encoding/json' not in content:
    content = content.replace('"context"', '"context"\n\t"encoding/json"\n\t"fmt"\n\t"net/http"')

new_logic = '''
	// Geocodificación inversa si lat/long están presentes y ubicación vacía
	if reporte.Ubicacion == "" && reporte.Latitud != 0 && reporte.Longitud != 0 {
		url := fmt.Sprintf("https://nominatim.openstreetmap.org/reverse?format=json&lat=%f&lon=%f", reporte.Latitud, reporte.Longitud)
		req, _ := http.NewRequest("GET", url, nil)
		req.Header.Set("User-Agent", "HuellitasApp/1.0")
		resp, err := http.DefaultClient.Do(req)
		if err == None and resp.StatusCode == 200:
			var result struct {
				DisplayName string `json:"display_name"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&result); err == nil {
				reporte.Ubicacion = result.DisplayName
			}
			resp.Body.Close()
		}
	}

	// Generar IDs para las imágenes
	for i := range reporte.Imagenes {
		imgID, _ := gonanoid.New(10)
		reporte.Imagenes[i].IDImagenMascota = imgID
		reporte.Imagenes[i].IDReporteMascota = id
	}
'''
# Fixing a small typo in the string above (None -> nil in Go, but this is a string)
new_logic = new_logic.replace('err == None', 'err == nil')

if 'Geocodificación inversa' not in content:
    content = content.replace('reporte.IDReporteMascota = id', 'reporte.IDReporteMascota = id' + new_logic)

with open(path, 'w', encoding='utf-8') as f:
    f.write(content)
