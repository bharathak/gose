// Licensed under the GNU Affero General Public License, Version 3.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.gnu.org/licenses/agpl-3.0.html
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package gose

/*
#cgo CFLAGS: -I${SRCDIR}
#cgo darwin LDFLAGS: -L/opt/homebrew/lib -L/usr/local/lib -lswe -lm
#cgo linux LDFLAGS: -L/usr/local/lib -L/usr/lib -lswe -lm -lpthread
#cgo !darwin,!linux,!windows LDFLAGS: -lswe -lm
#cgo windows LDFLAGS: -lswedll64
#include "swephexp.h"
#include "sweph.h"
#include <stdlib.h>
#include <stdint.h>
#include <string.h>
#include "cgo_helpers.h"

#if !defined(TLSOFF) && !defined(__APPLE__) && !defined(WIN32) && !defined(DOS32)
#define GOSE_HAS_TLS 1
#else
#define GOSE_HAS_TLS 0
#endif

#if GOSE_HAS_TLS && !defined(_WIN32) && !defined(MSDOS)
#include <pthread.h>
static pthread_key_t gose_tls_key;
static pthread_once_t gose_tls_once = PTHREAD_ONCE_INIT;

static void gose_tls_destructor(void *arg) {
	(void)arg;
	swe_close();
}

static void gose_tls_init_key(void) {
	pthread_key_create(&gose_tls_key, gose_tls_destructor);
}
#endif

// gose_shadow_state mirrors process-wide Swiss Ephemeris configuration under goseMutex
// so that on platforms where libswe uses thread-local storage (TLS = __thread on Linux,
// __declspec(thread) on 64-bit MSVC), any OS thread M scheduled by the Go runtime
// automatically receives identical configuration and swe_close() epochs.
struct gose_shadow_state {
	uint64_t epoch;
	uint64_t close_epoch;

	int ephe_set;
	char ephe_path[1024];

	int jpl_set;
	char jpl_fname[1024];

	int astro_set;
	char astro_models[256];
	int32 astro_iflag;

	int sid_set;
	int32 sid_mode;
	double sid_t0;
	double sid_ayan_t0;
	int sid_after_astro;

	int topo_set;
	double geolon;
	double geolat;
	double geoalt;

	int tid_set;
	double tid_acc;

	int deltat_set;
	double deltat_userdef;

	int interp_set;
	AS_BOOL interp_nut;

	int lapse_set;
	double lapse_rate;
};

static struct gose_shadow_state gose_shadow;

#if GOSE_HAS_TLS
static TLS uint64_t gose_tls_epoch = 0;
static TLS uint64_t gose_tls_close_epoch = 0;
#if !defined(_WIN32) && !defined(MSDOS)
static TLS int gose_tls_registered = 0;
#endif

static void gose_register_thread(void) {
#if !defined(_WIN32) && !defined(MSDOS)
	if (!gose_tls_registered) {
		pthread_once(&gose_tls_once, gose_tls_init_key);
		pthread_setspecific(gose_tls_key, (void *)1);
		gose_tls_registered = 1;
	}
#endif
}
#endif

static int gose_is_tls_enabled(void) {
	return GOSE_HAS_TLS;
}

static void gose_mark_current_thread_synced(void) {
#if GOSE_HAS_TLS
	gose_register_thread();
	gose_tls_epoch = gose_shadow.epoch;
	gose_tls_close_epoch = gose_shadow.close_epoch;
#endif
}

static void gose_sync_tls(void) {
#if GOSE_HAS_TLS
	gose_register_thread();
	if (gose_tls_epoch == gose_shadow.epoch && gose_tls_close_epoch == gose_shadow.close_epoch) {
		return;
	}
	if (gose_tls_close_epoch != gose_shadow.close_epoch) {
		swe_close();
		gose_tls_close_epoch = gose_shadow.close_epoch;
	}
	if (gose_shadow.ephe_set) {
		swe_set_ephe_path(gose_shadow.ephe_path);
	}
	if (gose_shadow.jpl_set) {
		swe_set_jpl_file(gose_shadow.jpl_fname);
	}
	if (gose_shadow.sid_after_astro) {
		if (gose_shadow.astro_set) {
			swe_set_astro_models(gose_shadow.astro_models, gose_shadow.astro_iflag);
		}
		if (gose_shadow.sid_set) {
			swe_set_sid_mode(gose_shadow.sid_mode, gose_shadow.sid_t0, gose_shadow.sid_ayan_t0);
		}
	} else {
		if (gose_shadow.sid_set) {
			swe_set_sid_mode(gose_shadow.sid_mode, gose_shadow.sid_t0, gose_shadow.sid_ayan_t0);
		}
		if (gose_shadow.astro_set) {
			swe_set_astro_models(gose_shadow.astro_models, gose_shadow.astro_iflag);
		}
	}
	if (gose_shadow.topo_set) {
		swe_set_topo(gose_shadow.geolon, gose_shadow.geolat, gose_shadow.geoalt);
	}
	if (gose_shadow.tid_set) {
		swe_set_tid_acc(gose_shadow.tid_acc);
	}
	if (gose_shadow.deltat_set) {
		swe_set_delta_t_userdef(gose_shadow.deltat_userdef);
	}
	if (gose_shadow.interp_set) {
		swe_set_interpolate_nut(gose_shadow.interp_nut);
	}
	if (gose_shadow.lapse_set) {
		swe_set_lapse_rate(gose_shadow.lapse_rate);
	}
	gose_tls_epoch = gose_shadow.epoch;
#endif
}

static void gose_record_close(void) {
#if GOSE_HAS_TLS
	gose_shadow.close_epoch++;
	gose_shadow.epoch++;
	// swe_close() resets jpl, astro_models, tid_acc, topo, and sid_mode while preserving ephepath
	gose_shadow.jpl_set = 0;
	gose_shadow.astro_set = 0;
	gose_shadow.sid_set = 0;
	gose_shadow.topo_set = 0;
	gose_shadow.tid_set = 0;
	gose_mark_current_thread_synced();
#endif
}

static void gose_record_ephe_path(const char *path) {
#if GOSE_HAS_TLS
	gose_shadow.ephe_set = 1;
	if (path == NULL) {
		gose_shadow.ephe_path[0] = '\0';
	} else {
		strncpy(gose_shadow.ephe_path, path, sizeof(gose_shadow.ephe_path) - 1);
		gose_shadow.ephe_path[sizeof(gose_shadow.ephe_path) - 1] = '\0';
	}
	gose_shadow.epoch++;
	gose_mark_current_thread_synced();
#else
	(void)path;
#endif
}

static void gose_record_jpl_file(const char *fname) {
#if GOSE_HAS_TLS
	gose_shadow.jpl_set = 1;
	if (fname == NULL) {
		gose_shadow.jpl_fname[0] = '\0';
	} else {
		strncpy(gose_shadow.jpl_fname, fname, sizeof(gose_shadow.jpl_fname) - 1);
		gose_shadow.jpl_fname[sizeof(gose_shadow.jpl_fname) - 1] = '\0';
	}
	gose_shadow.epoch++;
	gose_mark_current_thread_synced();
#else
	(void)fname;
#endif
}

static void gose_record_astro_models(const char *samod, int32 iflag) {
#if GOSE_HAS_TLS
	gose_shadow.astro_set = 1;
	if (samod == NULL) {
		gose_shadow.astro_models[0] = '\0';
	} else {
		strncpy(gose_shadow.astro_models, samod, sizeof(gose_shadow.astro_models) - 1);
		gose_shadow.astro_models[sizeof(gose_shadow.astro_models) - 1] = '\0';
	}
	gose_shadow.astro_iflag = iflag;
	gose_shadow.sid_after_astro = 0;
	gose_shadow.epoch++;
	gose_mark_current_thread_synced();
#else
	(void)samod;
	(void)iflag;
#endif
}

static void gose_record_sid_mode(int32 sid_mode, double t0, double ayan_t0) {
#if GOSE_HAS_TLS
	gose_shadow.sid_set = 1;
	gose_shadow.sid_mode = sid_mode;
	gose_shadow.sid_t0 = t0;
	gose_shadow.sid_ayan_t0 = ayan_t0;
	gose_shadow.sid_after_astro = 1;
	gose_shadow.epoch++;
	gose_mark_current_thread_synced();
#else
	(void)sid_mode;
	(void)t0;
	(void)ayan_t0;
#endif
}

static void gose_record_topo(double geolon, double geolat, double geoalt) {
#if GOSE_HAS_TLS
	if (gose_shadow.topo_set &&
	    gose_shadow.geolon == geolon &&
	    gose_shadow.geolat == geolat &&
	    gose_shadow.geoalt == geoalt) {
		return;
	}
	gose_shadow.topo_set = 1;
	gose_shadow.geolon = geolon;
	gose_shadow.geolat = geolat;
	gose_shadow.geoalt = geoalt;
	gose_shadow.epoch++;
	gose_mark_current_thread_synced();
#else
	(void)geolon;
	(void)geolat;
	(void)geoalt;
#endif
}

static void gose_record_tid_acc(double t_acc) {
#if GOSE_HAS_TLS
	gose_shadow.tid_set = 1;
	gose_shadow.tid_acc = t_acc;
	gose_shadow.epoch++;
	gose_mark_current_thread_synced();
#else
	(void)t_acc;
#endif
}

static void gose_record_deltat_userdef(double dt) {
#if GOSE_HAS_TLS
	gose_shadow.deltat_set = 1;
	gose_shadow.deltat_userdef = dt;
	gose_shadow.epoch++;
	gose_mark_current_thread_synced();
#else
	(void)dt;
#endif
}

static void gose_record_interpolate_nut(AS_BOOL do_interp) {
#if GOSE_HAS_TLS
	gose_shadow.interp_set = 1;
	gose_shadow.interp_nut = do_interp;
	gose_shadow.epoch++;
	gose_mark_current_thread_synced();
#else
	(void)do_interp;
#endif
}

static void gose_record_lapse_rate(double lapse_rate) {
#if GOSE_HAS_TLS
	gose_shadow.lapse_set = 1;
	gose_shadow.lapse_rate = lapse_rate;
	gose_shadow.epoch++;
	gose_mark_current_thread_synced();
#else
	(void)lapse_rate;
#endif
}
*/
import "C"
import (
	"bytes"
	"math"
	"unsafe"
)

const errNonFiniteInput = "invalid non-finite floating-point input"

// emptyCChar is a static NUL byte used when a nil or empty string is passed to C,
// ensuring C functions never dereference a NULL char* pointer.
var emptyCChar C.char

// spaceCChar is a static single-space NUL-terminated C string (" ") used by GetAstroModels
// when samod is nil/empty so swe_set_astro_models is a no-op without passing NULL to sprintf.
var spaceCChar = [2]C.char{' ', 0}

// goseTLSEnabled is true only when compiled for a platform where Swiss Ephemeris uses
// thread-local storage (e.g., Linux without -DTLSOFF or 64-bit MSVC without WIN32).
var goseTLSEnabled = C.gose_is_tls_enabled() != 0

// goseTLSDirty tracks whether any configuration setter or Close() has been invoked.
// Protected by goseMutex.
var goseTLSDirty bool

// syncTLS ensures the current OS thread's Swiss Ephemeris TLS state is up to date.
// On macOS or -DTLSOFF builds, goseTLSEnabled is false so this compiles to a single branch.
// Caller must hold goseMutex.
func syncTLS() {
	if goseTLSEnabled {
		C.gose_sync_tls()
	}
}

// recordImplicitTopo records implicit swe_set_topo(geopos[0..2]) mutations performed
// internally by Swiss Ephemeris C functions (RiseTrans, EclipseHow, Heliacal, etc.).
// Caller must hold goseMutex.
func recordImplicitTopo(geopos []float64) {
	if !goseTLSEnabled {
		return
	}
	var lon, lat, alt float64
	if len(geopos) > 0 {
		lon = geopos[0]
	}
	if len(geopos) > 1 {
		lat = geopos[1]
	}
	if len(geopos) > 2 {
		alt = geopos[2]
	}
	goseTLSDirty = true
	C.gose_record_topo(C.double(lon), C.double(lat), C.double(alt))
}

// goseScratch holds pre-allocated buffers and scalar variables protected by goseMutex.
// Using package-level scratch memory under goseMutex eliminates CGo pointer-escape heap
// allocations on hot paths while guaranteeing that Swiss Ephemeris C functions always
// receive valid, sufficiently sized buffers.
var goseScratch struct {
	serr   [256]byte
	star   [512]byte
	samod  [256]byte
	sdet   [4096]byte
	spname [256]byte
	cstr   [1024]byte

	out1 [50]float64
	out2 [50]float64
	out3 [50]float64
	out4 [50]float64

	in1 [6]float64
	in2 [6]float64
	in3 [6]float64

	d0, d1, d2         C.double
	i0, i1, i2, i3, i4 C.int32
	ci0                C.int
}

// isFinite reports whether x is neither NaN nor ±Inf.
func isFinite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}

// isFiniteSlice reports whether the first min(len(s), maxCheck) elements of s are finite.
func isFiniteSlice(s []float64, maxCheck int) bool {
	n := len(s)
	if n > maxCheck {
		n = maxCheck
	}
	for i := 0; i < n; i++ {
		if !isFinite(s[i]) {
			return false
		}
	}
	return true
}

// writeErrorString writes a NUL-terminated error message into serr when len(serr) > 0.
func writeErrorString(serr []byte, msg string) {
	if len(serr) == 0 {
		return
	}
	n := copy(serr[:len(serr)-1], msg)
	serr[n] = 0
}

// clearFloatSlice zeroes up to maxZero elements of s on error paths.
func clearFloatSlice(s []float64, maxZero int) {
	n := len(s)
	if n > maxZero {
		n = maxZero
	}
	if n > 0 {
		clear(s[:n])
	}
}

// doubleOutputPtr returns a *C.double backed directly by s if len(s) >= minLen,
// or backed by scratch[:minLen] if len(s) < minLen.
// Caller must hold goseMutex when scratch belongs to goseScratch.
func doubleOutputPtr(s []float64, minLen int, scratch []float64) *C.double {
	if len(s) >= minLen {
		return (*C.double)(unsafe.Pointer(unsafe.SliceData(s)))
	}
	clear(scratch[:minLen])
	return (*C.double)(unsafe.Pointer(unsafe.SliceData(scratch)))
}

// doubleInOutPtr returns a *C.double backed directly by s if len(s) >= minLen,
// or backed by scratch[:minLen] (initialized with the elements of s) if len(s) < minLen.
// Caller must hold goseMutex when scratch belongs to goseScratch.
func doubleInOutPtr(s []float64, minLen int, scratch []float64) *C.double {
	if len(s) >= minLen {
		return (*C.double)(unsafe.Pointer(unsafe.SliceData(s)))
	}
	clear(scratch[:minLen])
	copy(scratch[:minLen], s)
	return (*C.double)(unsafe.Pointer(unsafe.SliceData(scratch)))
}

// copyDoubleOutput copies scratch[:minLen] back into dst when 0 < len(dst) < minLen.
func copyDoubleOutput(dst []float64, minLen int, scratch []float64) {
	if len(dst) > 0 && len(dst) < minLen {
		copy(dst, scratch[:minLen])
	}
}

// doubleInputPtr ensures an input slice has at least minLen elements and never returns NULL.
// Caller must hold goseMutex when scratch belongs to goseScratch.
func doubleInputPtr(s []float64, minLen int, scratch []float64) *C.double {
	if len(s) >= minLen {
		return (*C.double)(unsafe.Pointer(unsafe.SliceData(s)))
	}
	clear(scratch[:minLen])
	copy(scratch[:minLen], s)
	return (*C.double)(unsafe.Pointer(unsafe.SliceData(scratch)))
}

// errorBufPtr returns a 256-byte *C.char buffer for Swiss Ephemeris error messages.
// Caller must hold goseMutex.
func errorBufPtr(serr []byte) *C.char {
	if len(serr) >= 256 {
		serr[0] = 0
		return (*C.char)(unsafe.Pointer(unsafe.SliceData(serr)))
	}
	goseScratch.serr[0] = 0
	return (*C.char)(unsafe.Pointer(&goseScratch.serr[0]))
}

// copyErrorBuf copies the NUL-terminated error message from goseScratch.serr into serr
// when 0 < len(serr) < 256, guaranteeing NUL-termination and avoiding stale byte leakage.
// Caller must hold goseMutex.
func copyErrorBuf(serr []byte) {
	if len(serr) == 0 || len(serr) >= 256 {
		return
	}
	if goseScratch.serr[0] == 0 {
		serr[0] = 0
		return
	}
	n := bytes.IndexByte(goseScratch.serr[:], 0)
	if n < 0 {
		n = len(goseScratch.serr)
	}
	if n >= len(serr) {
		n = len(serr) - 1
	}
	copy(serr[:n], goseScratch.serr[:n])
	serr[n] = 0
}

// cloneScratchCString allocates a dedicated NUL-terminated Go byte slice copy of a
// scratch C string when a caller passes a nil/empty slice to a *byte-returning API,
// preventing shared goseScratch pointers from escaping goseMutex.
func cloneScratchCString(scratch []byte) *byte {
	n := bytes.IndexByte(scratch, 0)
	if n < 0 {
		n = len(scratch)
	}
	out := make([]byte, n+1)
	copy(out, scratch[:n])
	return &out[0]
}

// copyScratchStringToBuf copies a NUL-terminated scratch C string into dst (len(dst) > 0),
// matching C buffer semantics for full buffers and preserving caller slice bounds on short buffers.
func copyScratchStringToBuf(dst []byte, scratch []byte) *byte {
	n := bytes.IndexByte(scratch, 0)
	if n < 0 {
		n = len(scratch)
	}
	if len(dst) > n {
		copy(dst[:n], scratch[:n])
		dst[n] = 0
	} else {
		copy(dst, scratch[:len(dst)])
	}
	return &dst[0]
}

// starInOutPtr copies star into goseScratch.star (512 bytes = 2*SeMaxStname),
// NUL-terminates it without clearing all 512 bytes, and returns (*C.char, hasOutSpace).
// Caller must hold goseMutex.
func starInOutPtr(star []byte) (*C.char, bool) {
	inLen := 0
	if len(star) > 0 {
		if idx := bytes.IndexByte(star, 0); idx >= 0 {
			inLen = idx
		} else {
			inLen = len(star)
		}
		n := inLen
		if n >= len(goseScratch.star) {
			n = len(goseScratch.star) - 1
		}
		copy(goseScratch.star[:n], star[:n])
		goseScratch.star[n] = 0
	} else {
		goseScratch.star[0] = 0
	}
	hasOutSpace := len(star) > inLen+1
	return (*C.char)(unsafe.Pointer(&goseScratch.star[0])), hasOutSpace
}

// optionalStarInOutPtr optimizes the common planet case where starname is nil or empty,
// returning active=false so copyStarOut never leaks stale goseScratch.star bytes into
// an empty caller buffer.
// Caller must hold goseMutex.
func optionalStarInOutPtr(star []byte) (ptr *C.char, active bool, hasOutSpace bool) {
	if len(star) == 0 || star[0] == 0 {
		return &emptyCChar, false, false
	}
	p, outSpace := starInOutPtr(star)
	return p, true, outSpace
}

// copyStarOut copies the formatted star name ("trad_name,bayer_name") written by C
// back into star when star has sufficient capacity for output.
// Caller must hold goseMutex.
func copyStarOut(star []byte, hasOutSpace bool) {
	if len(star) == 0 {
		return
	}
	outLen := bytes.IndexByte(goseScratch.star[:], 0)
	if outLen < 0 {
		outLen = len(goseScratch.star) - 1
	}
	if len(star) >= outLen+1 {
		copy(star[:outLen], goseScratch.star[:outLen])
		star[outLen] = 0
	} else if hasOutSpace {
		copy(star[:len(star)-1], goseScratch.star[:len(star)-1])
		star[len(star)-1] = 0
	}
}

// cStringInputPtr converts a byte slice into a NUL-terminated *C.char without heap allocation
// for strings up to 1023 bytes. Never returns NULL. Caller must hold goseMutex.
func cStringInputPtr(b []byte) *C.char {
	if len(b) == 0 {
		return &emptyCChar
	}
	if bytes.IndexByte(b, 0) >= 0 {
		return (*C.char)(unsafe.Pointer(unsafe.SliceData(b)))
	}
	if len(b) < len(goseScratch.cstr) {
		copy(goseScratch.cstr[:len(b)], b)
		goseScratch.cstr[len(b)] = 0
		return (*C.char)(unsafe.Pointer(&goseScratch.cstr[0]))
	}
	buf := make([]byte, len(b)+1)
	copy(buf, b)
	buf[len(b)] = 0
	return (*C.char)(unsafe.Pointer(unsafe.SliceData(buf)))
}

// goStringInputPtr converts a Go string into a NUL-terminated *C.char without heap allocation
// for strings up to 1023 bytes. Never returns NULL. Caller must hold goseMutex.
func goStringInputPtr(s string) *C.char {
	if len(s) == 0 {
		return &emptyCChar
	}
	if len(s) < len(goseScratch.cstr) {
		copy(goseScratch.cstr[:len(s)], s)
		goseScratch.cstr[len(s)] = 0
		return (*C.char)(unsafe.Pointer(&goseScratch.cstr[0]))
	}
	buf := make([]byte, len(s)+1)
	copy(buf, s)
	buf[len(s)] = 0
	return (*C.char)(unsafe.Pointer(unsafe.SliceData(buf)))
}

// houseCuspsMinLen returns the required cusp buffer length for the given house system.
// Gauquelin sectors ('G' or 'g') write 37 elements (indices 0..36); all other systems write 13 (indices 0..12).
func houseCuspsMinLen(hsys int) int {
	if hsys == 'G' || hsys == 'g' {
		return 37
	}
	return 13
}

// cCharToString safely converts a null-terminated *C.char into a Go string.
func cCharToString(p *C.char) string {
	if p == nil {
		return ""
	}
	return C.GoString(p)
}

// cCharToBytePtr returns *byte from *C.char for backward compatibility.
func cCharToBytePtr(p *C.char) *byte {
	return (*byte)(unsafe.Pointer(p))
}

// cBytesToString extracts a Go string from a null-terminated byte slice.
func cBytesToString(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	n := bytes.IndexByte(b, 0)
	if n < 0 {
		n = len(b)
	}
	return string(b[:n])
}

// C-shadow state recorders invoked by gose.go while holding goseMutex.
func recordCloseLocked() {
	if goseTLSEnabled {
		goseTLSDirty = true
		C.gose_record_close()
	}
}

func recordEphePathLocked(cpath *C.char) {
	if goseTLSEnabled {
		goseTLSDirty = true
		C.gose_record_ephe_path(cpath)
	}
}

func recordJplFileLocked(cfname *C.char) {
	if goseTLSEnabled {
		goseTLSDirty = true
		C.gose_record_jpl_file(cfname)
	}
}

func recordAstroModelsLocked(csamod *C.char, iflag int32) {
	if goseTLSEnabled {
		goseTLSDirty = true
		C.gose_record_astro_models(csamod, C.int32(iflag))
	}
}

func recordSidModeLocked(sidMode int, t0, ayanT0 float64) {
	if goseTLSEnabled {
		goseTLSDirty = true
		C.gose_record_sid_mode(C.int32(sidMode), C.double(t0), C.double(ayanT0))
	}
}

func recordTopoLocked(geolon, geolat, geoalt float64) {
	if goseTLSEnabled {
		goseTLSDirty = true
		C.gose_record_topo(C.double(geolon), C.double(geolat), C.double(geoalt))
	}
}

func recordTidAccLocked(tAcc float64) {
	if goseTLSEnabled {
		goseTLSDirty = true
		C.gose_record_tid_acc(C.double(tAcc))
	}
}

func recordDeltatUserdefLocked(dt float64) {
	if goseTLSEnabled {
		goseTLSDirty = true
		C.gose_record_deltat_userdef(C.double(dt))
	}
}

func recordInterpolateNutLocked(doInterpolate int32) {
	if goseTLSEnabled {
		goseTLSDirty = true
		C.gose_record_interpolate_nut(C.AS_BOOL(doInterpolate))
	}
}

func recordLapseRateLocked(lapseRate float64) {
	if goseTLSEnabled {
		goseTLSDirty = true
		C.gose_record_lapse_rate(C.double(lapseRate))
	}
}

// Ref returns the underlying C struct pointer for SweData (backward compatibility).
func (x *SweData) Ref() *C.struct_swe_data {
	if x == nil {
		return nil
	}
	return x.ref84c87565
}

// Free clears the underlying C struct reference on SweData (backward compatibility).
func (x *SweData) Free() {
	if x != nil {
		x.ref84c87565 = nil
	}
}
