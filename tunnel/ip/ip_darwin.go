package ip

/*
 * MacOS platform specific implementation to set SO_REUSEADDR, SO_REUSEPORT and TCP_QUICKACK.
 */
func setSocketOptions(fd uintptr) error {
	// NTS: REMOVED - see https://codeberg.org/uhppoted/uhppoted-core/issues/1
	// if err := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1); err != nil {
	// 	return err
	// }

	// NTS: REMOVED - see https://codeberg.org/uhppoted/uhppoted-core/issues/1
	// if err := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEPORT, 1); err != nil {
	// 	return err
	// }

	// NTS: seems TCP_QUICKACK not supported on MacOS
	// if err := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.TCP_QUICKACK, 1); err != nil {
	// 	return err
	// }

	return nil
}
