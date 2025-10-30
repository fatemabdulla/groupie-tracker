package handlers

import "main/models"

var ApiData *models.APIdata

func SetApiData(data *models.APIdata) {
	ApiData = data
}
