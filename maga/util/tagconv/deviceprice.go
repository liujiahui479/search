package tagconv

const (
	DevicePriceInValid    = 0
	DevicePriceLower1500  = 1
	DevicePrice1500To2500 = 2
	DevicePrice2500To3500 = 3
	DevicePrice3500To4500 = 4
	DevicePrice4500To6500 = 5
	DevicePriceUpper6500  = 6

	price0    = 0
	price1500 = 1500
	price2500 = 2500
	price3500 = 3500
	price4500 = 4500
	price6500 = 6500
)

func DevicePrice(price int64) int64 {
	switch {
	case price <= price0:
		return DevicePriceInValid
	case price <= price1500:
		return DevicePriceLower1500
	case price <= price2500:
		return DevicePrice1500To2500
	case price <= price3500:
		return DevicePrice2500To3500
	case price <= price4500:
		return DevicePrice3500To4500
	case price <= price6500:
		return DevicePrice4500To6500
	default:
		return DevicePriceUpper6500
	}
}
