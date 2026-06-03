package main

import "math"

// données de l'Afrique

type Coordonnees struct {
	latitude  float64
	longitude float64
}

var donnees map[string]Coordonnees

var min_latitude_Afrique float64 = -31
var max_latitude_Afrique float64 = 34
var min_longitude_Afrique float64 = -16
var max_longitude_Afrique float64 = 58

func init() {
	donnees = make(map[string]Coordonnees)
	donnees["Algeria"] = Coordonnees{latitude: 28.033886, longitude: 1.659626}
	donnees["Djibouti"] = Coordonnees{latitude: 11.825138, longitude: 42.590275}
	donnees["Egypt"] = Coordonnees{latitude: 26.820553, longitude: 30.802498}
	donnees["Western Sahara"] = Coordonnees{latitude: 24.215527, longitude: -12.885834}
	donnees["Eritrea"] = Coordonnees{latitude: 15.179384, longitude: 39.782334}
	donnees["Ethiopia"] = Coordonnees{latitude: 9.145, longitude: 40.489673}
	donnees["Gabon"] = Coordonnees{latitude: -0.803689, longitude: 11.609444}
	donnees["Ghana"] = Coordonnees{latitude: 7.946527, longitude: -1.023194}
	donnees["Gambia"] = Coordonnees{latitude: 13.443182, longitude: -15.310139}
	donnees["Guinea"] = Coordonnees{latitude: 9.945587, longitude: -9.696645}
	donnees["Equatorial Guinea"] = Coordonnees{latitude: 1.650801, longitude: 10.267895}
	donnees["Guinea-Bissau"] = Coordonnees{latitude: 11.803749, longitude: -15.180413}
	donnees["Kenya"] = Coordonnees{latitude: -0.023559, longitude: 37.906193}
	donnees["Comoros"] = Coordonnees{latitude: -11.875001, longitude: 43.872219}
	donnees["Liberia"] = Coordonnees{latitude: 6.428055, longitude: -9.429499}
	donnees["Lesotho"] = Coordonnees{latitude: -29.609988, longitude: 28.233608}
	donnees["Libya"] = Coordonnees{latitude: 26.3351, longitude: 17.228331}
	donnees["Morocco"] = Coordonnees{latitude: 31.791702, longitude: -7.09262}
	donnees["Madagascar"] = Coordonnees{latitude: -18.766947, longitude: 46.869107}
	donnees["Mali"] = Coordonnees{latitude: 17.570692, longitude: -3.996166}
	donnees["Mauritania"] = Coordonnees{latitude: 21.00789, longitude: -10.940835}
	donnees["Mauritius"] = Coordonnees{latitude: -20.348404, longitude: 57.552152}
	donnees["Malawi"] = Coordonnees{latitude: -13.254308, longitude: 34.301525}
	donnees["Mozambique"] = Coordonnees{latitude: -18.665695, longitude: 35.529562}
	donnees["Namibia"] = Coordonnees{latitude: -22.95764, longitude: 18.49041}
	donnees["Niger"] = Coordonnees{latitude: 17.607789, longitude: 8.081666}
	donnees["Nigeria"] = Coordonnees{latitude: 9.081999, longitude: 8.675277}
	donnees["Réunion"] = Coordonnees{latitude: -21.115141, longitude: 55.536384}
	donnees["Rwanda"] = Coordonnees{latitude: -1.940278, longitude: 29.873888}
	donnees["Seychelles"] = Coordonnees{latitude: -4.679574, longitude: 55.491977}
	donnees["Sudan"] = Coordonnees{latitude: 12.862807, longitude: 30.217636}
	donnees["South Sudan"] = Coordonnees{latitude: 7.8626845, longitude: 29.6949232}
	donnees["Saint Helena"] = Coordonnees{latitude: -24.143474, longitude: -10.030696}
	donnees["Sierra Leone"] = Coordonnees{latitude: 8.460555, longitude: -11.779889}
	donnees["Senegal"] = Coordonnees{latitude: 14.497401, longitude: -14.452362}
	donnees["Somalia"] = Coordonnees{latitude: 5.152149, longitude: 46.199616}
	donnees["São Tomé and Príncipe"] = Coordonnees{latitude: 0.18636, longitude: 6.613081}
	donnees["Swaziland"] = Coordonnees{latitude: -26.522503, longitude: 31.465866}
	donnees["Chad"] = Coordonnees{latitude: 15.454166, longitude: 18.732207}
	donnees["Togo"] = Coordonnees{latitude: 8.619543, longitude: 0.824782}
	donnees["Tunisia"] = Coordonnees{latitude: 33.886917, longitude: 9.537499}
	donnees["Tanzania"] = Coordonnees{latitude: -6.369028, longitude: 34.888822}
	donnees["Uganda"] = Coordonnees{latitude: 1.373333, longitude: 32.290275}
	donnees["Mayotte"] = Coordonnees{latitude: -12.8275, longitude: 45.166244}
	donnees["South Africa"] = Coordonnees{latitude: -30.559482, longitude: 22.937506}
	donnees["Zambia"] = Coordonnees{latitude: -13.133897, longitude: 27.849332}
	donnees["Zimbabwe"] = Coordonnees{latitude: -19.015438, longitude: 29.154857}
}

func minmax(objet map[string]Coordonnees) (minLat, maxLat, minLon, maxLon float64) {
	minLat = math.Inf(1)
	maxLat = math.Inf(-1)
	minLon = math.Inf(1)
	maxLon = math.Inf(-1)

	for _, c := range objet {
		if c.latitude < minLat {
			minLat = c.latitude
		}
		if c.latitude > maxLat {
			maxLat = c.latitude
		}
		if c.longitude < minLon {
			minLon = c.longitude
		}
		if c.longitude > maxLon {
			maxLon = c.longitude
		}
	}

	return
}
