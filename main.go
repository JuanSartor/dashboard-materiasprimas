package main

import (
	"database/sql"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type Consumo struct {
	MateriaPrima string
	Cantidad     int
	Precio       float64
	Proveedor    string
	Fecha        time.Time
}

var db *sql.DB

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	// Traer consumos de la BD
	rows, err := db.Query(`
		SELECT c.materia_prima, c.cantidad, c.precio, p.nombre, c.fecha
		FROM consumos c
		JOIN proveedores p ON c.proveedor_id = p.id
		ORDER BY c.fecha
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var consumos []Consumo
	var labels []string
	var valores []int

	for rows.Next() {
		var c Consumo
		if err := rows.Scan(&c.MateriaPrima, &c.Cantidad, &c.Precio, &c.Proveedor, &c.Fecha); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		consumos = append(consumos, c)

		// Para el gráfico: agrupamos por mes (ejemplo simplificado)
		labels = append(labels, c.Fecha.Format("2006-01"))
		valores = append(valores, c.Cantidad)
	}

	labelsJSON, _ := json.Marshal(labels)
	valoresJSON, _ := json.Marshal(valores)

	data := map[string]interface{}{
		"Consumos":   consumos,
		"LabelsJSON": template.JS(labelsJSON),
		"ValoresJSON": template.JS(valoresJSON),
	}

	tmpl, err := template.ParseFiles("templates/dashboard.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

func main() {
	var err error
	db, err = sql.Open("mysql", "root:@tcp(localhost:3306)/fabrica")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	http.HandleFunc("/", dashboardHandler)
	http.HandleFunc("/nuevo", nuevoHandler)

	log.Println("Servidor corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}





func nuevoHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodGet {
        // Mostrar el formulario
		w.Header().Set("Content-Type", "text/html")
        html := `
        <h2>Nuevo consumo</h2>
        <form method="post" action="/nuevo">
            Materia Prima: <input name="materia"><br>
            Cantidad: <input name="cantidad"><br>
            Precio: <input name="precio"><br>
            Proveedor: <select name="proveedor">
                <option value="1">Proveedor 1</option>
                <option value="2">Proveedor 2</option>
            </select><br>
            Fecha: <input type="date" name="fecha"><br>
            <button type="submit">Guardar</button>
        </form>
        `
        w.Write([]byte(html))
    } else if r.Method == http.MethodPost {
        // Procesar datos enviados
        materia := r.FormValue("materia")
        cantidad := r.FormValue("cantidad")
        precio := r.FormValue("precio")
        proveedor := r.FormValue("proveedor")
        fecha := r.FormValue("fecha")

        _, err := db.Exec("INSERT INTO consumos (materia_prima, cantidad, precio, proveedor_id, fecha) VALUES (?, ?, ?, ?, ?)",
            materia, cantidad, precio, proveedor, fecha)
        if err != nil {
            http.Error(w, "Error guardando consumo: "+err.Error(), 500)
            return
        }

        http.Redirect(w, r, "/", http.StatusSeeOther)
    }
}
