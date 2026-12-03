package discovery

import "testing"

func TestPhysicalDeviceIDGroupsEquivalentQueues(t *testing.T) {
	uri := "usb://Printer/POS-80?serial=42A954783430"

	first := physicalDeviceID(uri, "POS-80")
	second := physicalDeviceID(uri, "POS-80_Raw")

	if first != second {
		t.Fatalf("filas com a mesma URI devem partilhar ID: %s != %s", first, second)
	}
}

func TestPhysicalDeviceIDDifferentDevices(t *testing.T) {
	first := physicalDeviceID(
		"usb://Printer/POS-80?serial=111",
		"POS-80",
	)

	second := physicalDeviceID(
		"usb://Printer/POS-80?serial=222",
		"POS-80_Raw",
	)

	if first == second {
		t.Fatal("dispositivos com números de série diferentes não devem partilhar ID")
	}
}

func TestPhysicalDeviceIDWithoutURI(t *testing.T) {
	first := physicalDeviceID("", "POS-80")
	second := physicalDeviceID("", "POS-80_Raw")

	if first == second {
		t.Fatal("filas sem URI devem manter identificadores independentes")
	}
}
