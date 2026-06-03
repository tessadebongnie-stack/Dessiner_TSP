package main 
import (
	"os"
	"fmt")

const marge float64 = 30
var largeur float64 = 1000.0 - 2*marge
var hauteur float64 = 800.0 - 2*marge


func dessiner_points(objet map[string]Coordonnees){
	fichier, err := os.Create("mon_objet.svg")
	if err != nil {
		panic(err)
			}
	defer fichier.Close()
	fmt.Fprintln(
		fichier, 
		`<svg xmlns="http://www.w3.org/2000/svg" width="1000" height="800">`,
	)

	fmt.Fprintln(
    fichier,
    `<rect width="100%" height="100%" fill="white"/>`,
	)

	min_longitude_objet := min_longitude_Afrique
	max_longitude_objet := max_longitude_Afrique
	min_latitude_objet := min_latitude_Afrique
	max_latitude_objet := max_latitude_Afrique

	for _, pays := range objet {
		x := ((pays.longitude - min_longitude_objet) / (max_longitude_objet - min_longitude_objet) )* largeur + marge
		y := ((max_latitude_objet - pays.latitude) / (max_latitude_objet - min_latitude_objet)) * hauteur + marge

		fmt.Fprintf(
			fichier,
			`<circle cx="%.2f" cy="%.2f" r="3" fill="black "/>`	,		
			x,
			y,
		)

	}


	fmt.Fprintln(fichier, `</svg>`)

}


func dessiner_trajet(points map[string]Coord, trajet []string) {
    for i := 0; i < len(trajet)-1; i++ {
        p1 := points[trajet[i]]
        p2 := points[trajet[i+1]]

        DrawLine(p1.latitude, p1.longitude, p2.latitude, p2.longitude)
    }
}