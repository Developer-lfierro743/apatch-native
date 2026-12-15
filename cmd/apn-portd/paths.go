package main

const productionConfig = "/data/adb/apatch-native/config/ports.conf"

const productionSocket = "/data/adb/apatch-native/runtime/portd.sock"

func controlSocketPath(config string) string {
	if config == productionConfig {
		return productionSocket
	}

	return config + ".sock"
}
