package ip

/*
 * Linux platform specific implementation to set SO_REUSEADDR, SO_REUSEPORT and TCP_QUICKACK.
 */
func setSocketOptions(fd uintptr) error {
	// NTS: REMOVED - see https://codeberg.org/uhppoted/uhppoted-core/issues/1
	// if err := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1); err != nil {
	// 	return err
	// }

	// NTS: REMOVED - see https://codeberg.org/uhppoted/uhppoted-core/issues/1
	// if err := unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_REUSEPORT, 1); err != nil {
	// 	return err
	// }

	// NTS: TCP_QUICKACK is not permanent and the kernel may revert to delayed ACKs if it so chooses
	// if err := syscall.SetsockoptInt(int(fd), syscall.IPPROTO_TCP, syscall.TCP_QUICKACK, 1); err != nil {
	// 	return err
	// }

	return nil
}
