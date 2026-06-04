package main

func main() {
	europe := Europe()
	trajet := []string{
    "FR", "GI", "MT", "PT", "ES", "AD", "VA", "IT", "MC", "GR",
    "SM", "AL", "ME", "MK", "BA", "XK", "CH", "HR", "LI", "CY",
    "SI", "RS", "JE", "GG", "AT", "BG", "LU", "BE", "HU", "CZ",
    "DE", "RO", "NL", "SK", "TR", "IE", "IM", "MD", "PL", "GB",
    "DK", "UA", "LT", "BY", "NO", "LV", "FO", "SE", "EE", "FI",
    "FR",
}

	dessiner_points(europe)

	dessiner_trajet(europe, trajet)

}
