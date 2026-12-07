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
#include "swephexp.h"
#include "sweph.h"
#include <stdlib.h>
#include "cgo_helpers.h"
*/
import "C"
import (
	"bytes"
	"errors"
	"math"
	"sync"
	"time"
	"unsafe"
)

var (
	goseMutex       sync.Mutex
	versionOnce     sync.Once
	cachedVersionGo string
)

// Predefined ayanamsha names matching ayanamsa_name[] in sweph.c:130-179 (indices 0..46).
var ayanamsaNames = [SeNsidmPredef]string{
	"Fagan/Bradley",                    //  0 SE_SIDM_FAGAN_BRADLEY
	"Lahiri",                           //  1 SE_SIDM_LAHIRI
	"De Luce",                          //  2 SE_SIDM_DELUCE
	"Raman",                            //  3 SE_SIDM_RAMAN
	"Usha/Shashi",                      //  4 SE_SIDM_USHASHASHI
	"Krishnamurti",                     //  5 SE_SIDM_KRISHNAMURTI
	"Djwhal Khul",                      //  6 SE_SIDM_DJWHAL_KHUL
	"Yukteshwar",                       //  7 SE_SIDM_YUKTESHWAR
	"J.N. Bhasin",                      //  8 SE_SIDM_JN_BHASIN
	"Babylonian/Kugler 1",              //  9 SE_SIDM_BABYL_KUGLER1
	"Babylonian/Kugler 2",              // 10 SE_SIDM_BABYL_KUGLER2
	"Babylonian/Kugler 3",              // 11 SE_SIDM_BABYL_KUGLER3
	"Babylonian/Huber",                 // 12 SE_SIDM_BABYL_HUBER
	"Babylonian/Eta Piscium",           // 13 SE_SIDM_BABYL_ETPSC
	"Babylonian/Aldebaran = 15 Tau",    // 14 SE_SIDM_ALDEBARAN_15TAU
	"Hipparchos",                       // 15 SE_SIDM_HIPPARCHOS
	"Sassanian",                        // 16 SE_SIDM_SASSANIAN
	"Galact. Center = 0 Sag",           // 17 SE_SIDM_GALCENT_0SAG
	"J2000",                            // 18 SE_SIDM_J2000
	"J1900",                            // 19 SE_SIDM_J1900
	"B1950",                            // 20 SE_SIDM_B1950
	"Suryasiddhanta",                   // 21 SE_SIDM_SURYASIDDHANTA
	"Suryasiddhanta, mean Sun",         // 22 SE_SIDM_SURYASIDDHANTA_MSUN
	"Aryabhata",                        // 23 SE_SIDM_ARYABHATA
	"Aryabhata, mean Sun",              // 24 SE_SIDM_ARYABHATA_MSUN
	"SS Revati",                        // 25 SE_SIDM_SS_REVATI
	"SS Citra",                         // 26 SE_SIDM_SS_CITRA
	"True Citra",                       // 27 SE_SIDM_TRUE_CITRA
	"True Revati",                      // 28 SE_SIDM_TRUE_REVATI
	"True Pushya (PVRN Rao)",           // 29 SE_SIDM_TRUE_PUSHYA
	"Galactic Center (Gil Brand)",      // 30 SE_SIDM_GALCENT_RGILBRAND
	"Galactic Equator (IAU1958)",       // 31 SE_SIDM_GALEQU_IAU1958
	"Galactic Equator",                 // 32 SE_SIDM_GALEQU_TRUE
	"Galactic Equator mid-Mula",        // 33 SE_SIDM_GALEQU_MULA
	"Skydram (Mardyks)",                // 34 SE_SIDM_GALALIGN_MARDYKS
	"True Mula (Chandra Hari)",         // 35 SE_SIDM_TRUE_MULA
	"Dhruva/Gal.Center/Mula (Wilhelm)", // 36 SE_SIDM_GALCENT_MULA_WILHELM
	"Aryabhata 522",                    // 37 SE_SIDM_ARYABHATA_522
	"Babylonian/Britton",               // 38 SE_SIDM_BABYL_BRITTON
	"\"Vedic\"/Sheoran",                // 39 SE_SIDM_TRUE_SHEORAN
	"Cochrane (Gal.Center = 0 Cap)",    // 40 SE_SIDM_GALCENT_COCHRANE
	"Galactic Equator (Fiorenza)",      // 41 SE_SIDM_GALEQU_FIORENZA
	"Vettius Valens",                   // 42 SE_SIDM_VALENS_MOON
	"Lahiri 1940",                      // 43 SE_SIDM_LAHIRI_1940
	"Lahiri VP285",                     // 44 SE_SIDM_LAHIRI_VP285
	"Krishnamurti-Senthilathiban",      // 45 SE_SIDM_KRISHNAMURTI_VP291
	"Lahiri ICRC",                      // 46 SE_SIDM_LAHIRI_ICRC
}

// Static NUL-terminated house name byte arrays backing HouseName(hsys) *byte without heap allocation or races.
var (
	hnameEqual       = [...]byte{'e', 'q', 'u', 'a', 'l', 0}
	hnameAlcabitius  = [...]byte{'A', 'l', 'c', 'a', 'b', 'i', 't', 'i', 'u', 's', 0}
	hnameCampanus    = [...]byte{'C', 'a', 'm', 'p', 'a', 'n', 'u', 's', 0}
	hnameEqualMC     = [...]byte{'e', 'q', 'u', 'a', 'l', ' ', '(', 'M', 'C', ')', 0}
	hnameCarter      = [...]byte{'C', 'a', 'r', 't', 'e', 'r', ' ', 'p', 'o', 'l', 'i', '-', 'e', 'q', 'u', '.', 0}
	hnameGauquelin   = [...]byte{'G', 'a', 'u', 'q', 'u', 'e', 'l', 'i', 'n', ' ', 's', 'e', 'c', 't', 'o', 'r', 's', 0}
	hnameHorizon     = [...]byte{'h', 'o', 'r', 'i', 'z', 'o', 'n', '/', 'a', 'z', 'i', 'm', 'u', 't', 0}
	hnameSunshine    = [...]byte{'S', 'u', 'n', 's', 'h', 'i', 'n', 'e', 0}
	hnameSunshineAlt = [...]byte{'S', 'u', 'n', 's', 'h', 'i', 'n', 'e', '/', 'a', 'l', 't', '.', 0}
	hnameSavardA     = [...]byte{'S', 'a', 'v', 'a', 'r', 'd', '-', 'A', 0}
	hnameKoch        = [...]byte{'K', 'o', 'c', 'h', 0}
	hnamePullenSD    = [...]byte{'P', 'u', 'l', 'l', 'e', 'n', ' ', 'S', 'D', 0}
	hnameMorinus     = [...]byte{'M', 'o', 'r', 'i', 'n', 'u', 's', 0}
	hnameEqualAries  = [...]byte{'e', 'q', 'u', 'a', 'l', '/', '1', '=', 'A', 'r', 'i', 'e', 's', 0}
	hnamePorphyry    = [...]byte{'P', 'o', 'r', 'p', 'h', 'y', 'r', 'y', 0}
	hnamePullenSR    = [...]byte{'P', 'u', 'l', 'l', 'e', 'n', ' ', 'S', 'R', 0}
	hnameRegiomont   = [...]byte{'R', 'e', 'g', 'i', 'o', 'm', 'o', 'n', 't', 'a', 'n', 'u', 's', 0}
	hnameSripati     = [...]byte{'S', 'r', 'i', 'p', 'a', 't', 'i', 0}
	hnamePolichPage  = [...]byte{'P', 'o', 'l', 'i', 'c', 'h', '/', 'P', 'a', 'g', 'e', 0}
	hnameKrusinski   = [...]byte{'K', 'r', 'u', 's', 'i', 'n', 's', 'k', 'i', '-', 'P', 'i', 's', 'a', '-', 'G', 'o', 'e', 'l', 'z', 'e', 'r', 0}
	hnameVehlow      = [...]byte{'e', 'q', 'u', 'a', 'l', '/', 'V', 'e', 'h', 'l', 'o', 'w', 0}
	hnameWholeSign   = [...]byte{'e', 'q', 'u', 'a', 'l', '/', ' ', 'w', 'h', 'o', 'l', 'e', ' ', 's', 'i', 'g', 'n', 0}
	hnameAxial       = [...]byte{'a', 'x', 'i', 'a', 'l', ' ', 'r', 'o', 't', 'a', 't', 'i', 'o', 'n', ' ', 's', 'y', 's', 't', 'e', 'm', '/', 'M', 'e', 'r', 'i', 'd', 'i', 'a', 'n', ' ', 'h', 'o', 'u', 's', 'e', 's', 0}
	hnameAPC         = [...]byte{'A', 'P', 'C', ' ', 'h', 'o', 'u', 's', 'e', 's', 0}
	hnamePlacidus    = [...]byte{'P', 'l', 'a', 'c', 'i', 'd', 'u', 's', 0}
)

// HeliacalUt function as declared in swephexp.h:679
func HeliacalUt(tjdstartUt float64, geopos []float64, datm []float64, dobs []float64, objectName []byte, typeEvent int, iflag int, dret []float64, serr []byte) int32 {
	if !isFinite(tjdstartUt) || !isFiniteSlice(geopos, 3) || !isFiniteSlice(datm, 4) || !isFiniteSlice(dobs, 6) {
		clearFloatSlice(dret, 50)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cgeopos := doubleInputPtr(geopos, 3, goseScratch.in1[:])
	cdatm := doubleInOutPtr(datm, 4, goseScratch.in2[:])
	cdobs := doubleInOutPtr(dobs, 6, goseScratch.in3[:])
	cobjectName := cStringInputPtr(objectName)
	cdret := doubleOutputPtr(dret, 50, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_heliacal_ut(C.double(tjdstartUt), cgeopos, cdatm, cdobs, cobjectName, C.int32(typeEvent), C.int32(iflag), cdret, pserr)
	recordImplicitTopo(geopos)
	copyDoubleOutput(datm, 4, goseScratch.in2[:])
	copyDoubleOutput(dobs, 6, goseScratch.in3[:])
	copyDoubleOutput(dret, 50, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// HeliacalPhenoUt function as declared in swephexp.h:680
func HeliacalPhenoUt(tjdUt float64, geopos []float64, datm []float64, dobs []float64, objectName []byte, typeEvent int, helflag int, darr []float64, serr []byte) int32 {
	if !isFinite(tjdUt) || !isFiniteSlice(geopos, 3) || !isFiniteSlice(datm, 4) || !isFiniteSlice(dobs, 6) {
		clearFloatSlice(darr, 50)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cgeopos := doubleInputPtr(geopos, 3, goseScratch.in1[:])
	cdatm := doubleInOutPtr(datm, 4, goseScratch.in2[:])
	cdobs := doubleInOutPtr(dobs, 6, goseScratch.in3[:])
	cobjectName := cStringInputPtr(objectName)
	cdarr := doubleOutputPtr(darr, 50, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_heliacal_pheno_ut(C.double(tjdUt), cgeopos, cdatm, cdobs, cobjectName, C.int32(typeEvent), C.int32(helflag), cdarr, pserr)
	recordImplicitTopo(geopos)
	copyDoubleOutput(datm, 4, goseScratch.in2[:])
	copyDoubleOutput(dobs, 6, goseScratch.in3[:])
	copyDoubleOutput(darr, 50, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// VisLimitMag function as declared in swephexp.h:681
func VisLimitMag(tjdut float64, geopos []float64, datm []float64, dobs []float64, objectName []byte, helflag int, dret []float64, serr []byte) int32 {
	if !isFinite(tjdut) || !isFiniteSlice(geopos, 3) || !isFiniteSlice(datm, 4) || !isFiniteSlice(dobs, 6) {
		clearFloatSlice(dret, 50)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cgeopos := doubleInputPtr(geopos, 3, goseScratch.in1[:])
	cdatm := doubleInOutPtr(datm, 4, goseScratch.in2[:])
	cdobs := doubleInOutPtr(dobs, 6, goseScratch.in3[:])
	cobjectName, hasOutSpace := starInOutPtr(objectName)
	cdret := doubleOutputPtr(dret, 50, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_vis_limit_mag(C.double(tjdut), cgeopos, cdatm, cdobs, cobjectName, C.int32(helflag), cdret, pserr)
	recordImplicitTopo(geopos)
	copyDoubleOutput(datm, 4, goseScratch.in2[:])
	copyDoubleOutput(dobs, 6, goseScratch.in3[:])
	copyStarOut(objectName, hasOutSpace)
	copyDoubleOutput(dret, 50, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// HeliacalAngle function as declared in swephexp.h:684
func HeliacalAngle(tjdut float64, dgeo []float64, datm []float64, dobs []float64, helflag int, mag float64, aziObj float64, aziSun float64, aziMoon float64, altMoon float64, dret []float64, serr []byte) int32 {
	if !isFinite(tjdut) || !isFinite(mag) || !isFinite(aziObj) || !isFinite(aziSun) || !isFinite(aziMoon) || !isFinite(altMoon) ||
		!isFiniteSlice(dgeo, 3) || !isFiniteSlice(datm, 4) || !isFiniteSlice(dobs, 6) {
		clearFloatSlice(dret, 50)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cdgeo := doubleInputPtr(dgeo, 3, goseScratch.in1[:])
	cdatm := doubleInOutPtr(datm, 4, goseScratch.in2[:])
	cdobs := doubleInOutPtr(dobs, 6, goseScratch.in3[:])
	cdret := doubleOutputPtr(dret, 50, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_heliacal_angle(C.double(tjdut), cdgeo, cdatm, cdobs, C.int32(helflag), C.double(mag), C.double(aziObj), C.double(aziSun), C.double(aziMoon), C.double(altMoon), cdret, pserr)
	copyDoubleOutput(datm, 4, goseScratch.in2[:])
	copyDoubleOutput(dobs, 6, goseScratch.in3[:])
	copyDoubleOutput(dret, 50, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// TopoArcusVisionis function as declared in swephexp.h:685
func TopoArcusVisionis(tjdut float64, dgeo []float64, datm []float64, dobs []float64, helflag int, mag float64, aziObj float64, altObj float64, aziSun float64, aziMoon float64, altMoon float64, dret []float64, serr []byte) int32 {
	if !isFinite(tjdut) || !isFinite(mag) || !isFinite(aziObj) || !isFinite(altObj) || !isFinite(aziSun) || !isFinite(aziMoon) || !isFinite(altMoon) ||
		!isFiniteSlice(dgeo, 3) || !isFiniteSlice(datm, 4) || !isFiniteSlice(dobs, 6) {
		clearFloatSlice(dret, 50)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cdgeo := doubleInputPtr(dgeo, 3, goseScratch.in1[:])
	cdatm := doubleInOutPtr(datm, 4, goseScratch.in2[:])
	cdobs := doubleInOutPtr(dobs, 6, goseScratch.in3[:])
	cdret := doubleOutputPtr(dret, 50, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_topo_arcus_visionis(C.double(tjdut), cdgeo, cdatm, cdobs, C.int32(helflag), C.double(mag), C.double(aziObj), C.double(altObj), C.double(aziSun), C.double(aziMoon), C.double(altMoon), cdret, pserr)
	copyDoubleOutput(datm, 4, goseScratch.in2[:])
	copyDoubleOutput(dobs, 6, goseScratch.in3[:])
	copyDoubleOutput(dret, 50, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// SetAstroModels function as declared in swephexp.h:689
func SetAstroModels(samod []byte, iflag int32) {
	goseMutex.Lock()
	syncTLS()
	csamod := cStringInputPtr(samod)
	C.swe_set_astro_models(csamod, C.int32(iflag))
	recordAstroModelsLocked(csamod, iflag)
	goseMutex.Unlock()
}

// GetAstroModels function as declared in swephexp.h:690
func GetAstroModels(samod []byte, sdet []byte, iflag int32) {
	goseMutex.Lock()
	syncTLS()
	goseScratch.sdet[0] = 0
	var csamod *C.char
	hasModelSpec := false
	if len(samod) > 0 && samod[0] != 0 {
		n := bytes.IndexByte(samod, 0)
		if n < 0 {
			n = len(samod)
		}
		if n >= len(goseScratch.samod) {
			n = len(goseScratch.samod) - 1
		}
		copy(goseScratch.samod[:n], samod[:n])
		goseScratch.samod[n] = 0
		csamod = (*C.char)(unsafe.Pointer(&goseScratch.samod[0]))
		b0 := goseScratch.samod[0]
		if (b0 >= '0' && b0 <= '9') || (n >= 2 && b0 == 'S' && goseScratch.samod[1] == 'E') {
			hasModelSpec = true
		}
	} else {
		// Pass " " rather than "" or NULL when samod is nil/empty:
		// "" would reset swed.astro_models to SE2.10.04 defaults in swe_set_astro_models(),
		// while NULL would pass a NULL %s pointer to sprintf() in swephlib.c:4723.
		csamod = &spaceCChar[0]
	}
	csdet := (*C.char)(unsafe.Pointer(&goseScratch.sdet[0]))
	C.swe_get_astro_models(csamod, csdet, C.int32(iflag))
	if hasModelSpec {
		recordAstroModelsLocked(csamod, iflag)
	}
	if len(sdet) > 0 {
		outLen := bytes.IndexByte(goseScratch.sdet[:], 0)
		if outLen < 0 {
			outLen = len(goseScratch.sdet) - 1
		}
		if len(sdet) > outLen {
			copy(sdet[:outLen], goseScratch.sdet[:outLen])
			sdet[outLen] = 0
		} else {
			copy(sdet[:len(sdet)-1], goseScratch.sdet[:len(sdet)-1])
			sdet[len(sdet)-1] = 0
		}
	}
	goseMutex.Unlock()
}

// Version function as declared in swephexp.h:696
func Version(arg0 []byte) *byte {
	if len(arg0) >= 256 {
		ret := C.swe_version((*C.char)(unsafe.Pointer(unsafe.SliceData(arg0))))
		return cCharToBytePtr(ret)
	}
	goseMutex.Lock()
	goseScratch.spname[0] = 0
	C.swe_version((*C.char)(unsafe.Pointer(&goseScratch.spname[0])))
	var ptr *byte
	if len(arg0) > 0 {
		ptr = copyScratchStringToBuf(arg0, goseScratch.spname[:])
	} else {
		ptr = cloneScratchCString(goseScratch.spname[:])
	}
	goseMutex.Unlock()
	return ptr
}

// GetDenum function as declared in swephexp.h:697
func GetDenum() int32 {
	goseMutex.Lock()
	syncTLS()
	ret := C.swe_get_denum()
	goseMutex.Unlock()
	return int32(ret)
}

// GetLibraryPath function as declared in swephexp.h:698
func GetLibraryPath(arg0 []byte) *byte {
	if len(arg0) >= 256 {
		goseMutex.Lock()
		ret := C.swe_get_library_path((*C.char)(unsafe.Pointer(unsafe.SliceData(arg0))))
		goseMutex.Unlock()
		return cCharToBytePtr(ret)
	}
	goseMutex.Lock()
	goseScratch.spname[0] = 0
	C.swe_get_library_path((*C.char)(unsafe.Pointer(&goseScratch.spname[0])))
	var ptr *byte
	if len(arg0) > 0 {
		ptr = copyScratchStringToBuf(arg0, goseScratch.spname[:])
	} else {
		ptr = cloneScratchCString(goseScratch.spname[:])
	}
	goseMutex.Unlock()
	return ptr
}

// Calc function as declared in swephexp.h:701
func Calc(tjd float64, ipl int, iflag int, xx []float64, serr []byte) int32 {
	if !isFinite(tjd) {
		clearFloatSlice(xx, 6)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	pxx := doubleOutputPtr(xx, 6, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_calc(C.double(tjd), C.int(ipl), C.int32(iflag), pxx, pserr)
	copyDoubleOutput(xx, 6, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// CalcUt function as declared in swephexp.h:706
func CalcUt(tjdUt float64, ipl int, iflag int, xx []float64, serr []byte) int32 {
	if !isFinite(tjdUt) {
		clearFloatSlice(xx, 6)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	pxx := doubleOutputPtr(xx, 6, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_calc_ut(C.double(tjdUt), C.int32(ipl), C.int32(iflag), pxx, pserr)
	copyDoubleOutput(xx, 6, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// CalcPctr function as declared in swephexp.h:709
func CalcPctr(tjd float64, ipl int, iplctr int, iflag int, xxret []float64, serr []byte) int32 {
	if !isFinite(tjd) {
		clearFloatSlice(xxret, 6)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	pxx := doubleOutputPtr(xxret, 6, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_calc_pctr(C.double(tjd), C.int32(ipl), C.int32(iplctr), C.int32(iflag), pxx, pserr)
	copyDoubleOutput(xxret, 6, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// crossingErrorReturn returns the Swiss Ephemeris error sentinel (< jdStart) for Solcross/Mooncross.
func crossingErrorReturn(jdStart float64) float64 {
	if isFinite(jdStart) {
		return jdStart - 1.0
	}
	return -1.0
}

// Solcross function as declared in swephexp.h:711
func Solcross(x2cross float64, jdEt float64, flag int32, serr []byte) float64 {
	if !isFinite(x2cross) || !isFinite(jdEt) {
		writeErrorString(serr, errNonFiniteInput)
		return crossingErrorReturn(jdEt)
	}
	goseMutex.Lock()
	syncTLS()
	pserr := errorBufPtr(serr)
	ret := C.swe_solcross(C.double(x2cross), C.double(jdEt), C.int32(flag), pserr)
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return float64(ret)
}

// SolcrossUt function as declared in swephexp.h:712
func SolcrossUt(x2cross float64, jdUt float64, flag int32, serr []byte) float64 {
	if !isFinite(x2cross) || !isFinite(jdUt) {
		writeErrorString(serr, errNonFiniteInput)
		return crossingErrorReturn(jdUt)
	}
	goseMutex.Lock()
	syncTLS()
	pserr := errorBufPtr(serr)
	ret := C.swe_solcross_ut(C.double(x2cross), C.double(jdUt), C.int32(flag), pserr)
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return float64(ret)
}

// Mooncross function as declared in swephexp.h:713
func Mooncross(x2cross float64, jdEt float64, flag int32, serr []byte) float64 {
	if !isFinite(x2cross) || !isFinite(jdEt) {
		writeErrorString(serr, errNonFiniteInput)
		return crossingErrorReturn(jdEt)
	}
	goseMutex.Lock()
	syncTLS()
	pserr := errorBufPtr(serr)
	ret := C.swe_mooncross(C.double(x2cross), C.double(jdEt), C.int32(flag), pserr)
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return float64(ret)
}

// MooncrossUt function as declared in swephexp.h:714
func MooncrossUt(x2cross float64, jdUt float64, flag int32, serr []byte) float64 {
	if !isFinite(x2cross) || !isFinite(jdUt) {
		writeErrorString(serr, errNonFiniteInput)
		return crossingErrorReturn(jdUt)
	}
	goseMutex.Lock()
	syncTLS()
	pserr := errorBufPtr(serr)
	ret := C.swe_mooncross_ut(C.double(x2cross), C.double(jdUt), C.int32(flag), pserr)
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return float64(ret)
}

// MooncrossNode function as declared in swephexp.h:715
func MooncrossNode(jdEt float64, flag int32, xlon []float64, xlat []float64, serr []byte) float64 {
	if !isFinite(jdEt) {
		clearFloatSlice(xlon, 1)
		clearFloatSlice(xlat, 1)
		writeErrorString(serr, errNonFiniteInput)
		return -1.0
	}
	goseMutex.Lock()
	syncTLS()
	goseScratch.d0 = 0
	goseScratch.d1 = 0
	pserr := errorBufPtr(serr)
	ret := C.swe_mooncross_node(C.double(jdEt), C.int32(flag), &goseScratch.d0, &goseScratch.d1, pserr)
	if len(xlon) > 0 {
		xlon[0] = float64(goseScratch.d0)
	}
	if len(xlat) > 0 {
		xlat[0] = float64(goseScratch.d1)
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return float64(ret)
}

// MooncrossNodeUt function as declared in swephexp.h:716
func MooncrossNodeUt(jdUt float64, flag int32, xlon []float64, xlat []float64, serr []byte) float64 {
	if !isFinite(jdUt) {
		clearFloatSlice(xlon, 1)
		clearFloatSlice(xlat, 1)
		writeErrorString(serr, errNonFiniteInput)
		return -1.0
	}
	goseMutex.Lock()
	syncTLS()
	goseScratch.d0 = 0
	goseScratch.d1 = 0
	pserr := errorBufPtr(serr)
	ret := C.swe_mooncross_node_ut(C.double(jdUt), C.int32(flag), &goseScratch.d0, &goseScratch.d1, pserr)
	if len(xlon) > 0 {
		xlon[0] = float64(goseScratch.d0)
	}
	if len(xlat) > 0 {
		xlat[0] = float64(goseScratch.d1)
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return float64(ret)
}

// HelioCross function as declared in swephexp.h:717
func HelioCross(ipl int32, x2cross float64, jdEt float64, iflag int32, dir int32, jdCross []float64, serr []byte) int32 {
	if !isFinite(x2cross) || !isFinite(jdEt) {
		clearFloatSlice(jdCross, 1)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	goseScratch.d0 = 0
	pserr := errorBufPtr(serr)
	ret := C.swe_helio_cross(C.int32(ipl), C.double(x2cross), C.double(jdEt), C.int32(iflag), C.int32(dir), &goseScratch.d0, pserr)
	if len(jdCross) > 0 {
		jdCross[0] = float64(goseScratch.d0)
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// HelioCrossUt function as declared in swephexp.h:718
func HelioCrossUt(ipl int32, x2cross float64, jdUt float64, iflag int32, dir int32, jdCross []float64, serr []byte) int32 {
	if !isFinite(x2cross) || !isFinite(jdUt) {
		clearFloatSlice(jdCross, 1)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	goseScratch.d0 = 0
	pserr := errorBufPtr(serr)
	ret := C.swe_helio_cross_ut(C.int32(ipl), C.double(x2cross), C.double(jdUt), C.int32(iflag), C.int32(dir), &goseScratch.d0, pserr)
	if len(jdCross) > 0 {
		jdCross[0] = float64(goseScratch.d0)
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// Fixstar function as declared in swephexp.h:721
func Fixstar(star []byte, tjd float64, iflag int, xx []float64, serr []byte) int32 {
	if !isFinite(tjd) {
		clearFloatSlice(xx, 6)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cstar, hasOutSpace := starInOutPtr(star)
	pxx := doubleOutputPtr(xx, 6, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_fixstar(cstar, C.double(tjd), C.int32(iflag), pxx, pserr)
	if ret >= 0 {
		copyStarOut(star, hasOutSpace)
	}
	copyDoubleOutput(xx, 6, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// FixstarUt function as declared in swephexp.h:726
func FixstarUt(star []byte, tjdUt float64, iflag int, xx []float64, serr []byte) int32 {
	if !isFinite(tjdUt) {
		clearFloatSlice(xx, 6)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cstar, hasOutSpace := starInOutPtr(star)
	pxx := doubleOutputPtr(xx, 6, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_fixstar_ut(cstar, C.double(tjdUt), C.int32(iflag), pxx, pserr)
	if ret >= 0 {
		copyStarOut(star, hasOutSpace)
	}
	copyDoubleOutput(xx, 6, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// FixstarMag function as declared in swephexp.h:729
func FixstarMag(star []byte, mag []float64, serr []byte) int32 {
	goseMutex.Lock()
	syncTLS()
	cstar, hasOutSpace := starInOutPtr(star)
	goseScratch.d0 = 0
	pserr := errorBufPtr(serr)
	ret := C.swe_fixstar_mag(cstar, &goseScratch.d0, pserr)
	if ret >= 0 {
		copyStarOut(star, hasOutSpace)
	}
	if len(mag) > 0 {
		mag[0] = float64(goseScratch.d0)
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// Fixstar2 function as declared in swephexp.h:731
func Fixstar2(star []byte, tjd float64, iflag int, xx []float64, serr []byte) int32 {
	if !isFinite(tjd) {
		clearFloatSlice(xx, 6)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cstar, hasOutSpace := starInOutPtr(star)
	pxx := doubleOutputPtr(xx, 6, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_fixstar2(cstar, C.double(tjd), C.int32(iflag), pxx, pserr)
	if ret >= 0 {
		copyStarOut(star, hasOutSpace)
	}
	copyDoubleOutput(xx, 6, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// Fixstar2Ut function as declared in swephexp.h:736
func Fixstar2Ut(star []byte, tjdUt float64, iflag int, xx []float64, serr []byte) int32 {
	if !isFinite(tjdUt) {
		clearFloatSlice(xx, 6)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cstar, hasOutSpace := starInOutPtr(star)
	pxx := doubleOutputPtr(xx, 6, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_fixstar2_ut(cstar, C.double(tjdUt), C.int32(iflag), pxx, pserr)
	if ret >= 0 {
		copyStarOut(star, hasOutSpace)
	}
	copyDoubleOutput(xx, 6, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// Fixstar2Mag function as declared in swephexp.h:739
func Fixstar2Mag(star []byte, mag []float64, serr []byte) int32 {
	goseMutex.Lock()
	syncTLS()
	cstar, hasOutSpace := starInOutPtr(star)
	goseScratch.d0 = 0
	pserr := errorBufPtr(serr)
	ret := C.swe_fixstar2_mag(cstar, &goseScratch.d0, pserr)
	if ret >= 0 {
		copyStarOut(star, hasOutSpace)
	}
	if len(mag) > 0 {
		mag[0] = float64(goseScratch.d0)
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// Close function as declared in swephexp.h:742
func Close() {
	goseMutex.Lock()
	C.swe_close()
	recordCloseLocked()
	goseMutex.Unlock()
}

// SetEphePath function as declared in swephexp.h:745
func SetEphePath(path []byte) {
	goseMutex.Lock()
	syncTLS()
	cpath := cStringInputPtr(path)
	C.swe_set_ephe_path(cpath)
	recordEphePathLocked(cpath)
	goseMutex.Unlock()
}

// SetJplFile function as declared in swephexp.h:748
func SetJplFile(fname []byte) {
	goseMutex.Lock()
	syncTLS()
	cfname := cStringInputPtr(fname)
	C.swe_set_jpl_file(cfname)
	recordJplFileLocked(cfname)
	goseMutex.Unlock()
}

// GetPlanetName function as declared in swephexp.h:751
func GetPlanetName(ipl int, spname []byte) *byte {
	goseMutex.Lock()
	syncTLS()
	if len(spname) >= 256 {
		ret := C.swe_get_planet_name(C.int(ipl), (*C.char)(unsafe.Pointer(unsafe.SliceData(spname))))
		goseMutex.Unlock()
		return cCharToBytePtr(ret)
	}
	goseScratch.spname[0] = 0
	C.swe_get_planet_name(C.int(ipl), (*C.char)(unsafe.Pointer(&goseScratch.spname[0])))
	var ptr *byte
	if len(spname) > 0 {
		ptr = copyScratchStringToBuf(spname, goseScratch.spname[:])
	} else {
		ptr = cloneScratchCString(goseScratch.spname[:])
	}
	goseMutex.Unlock()
	return ptr
}

// SetTopo function as declared in swephexp.h:754
func SetTopo(geolon float64, geolat float64, geoalt float64) {
	if !isFinite(geolon) || !isFinite(geolat) || !isFinite(geoalt) {
		return
	}
	goseMutex.Lock()
	syncTLS()
	C.swe_set_topo(C.double(geolon), C.double(geolat), C.double(geoalt))
	recordTopoLocked(geolon, geolat, geoalt)
	goseMutex.Unlock()
}

// SetSidMode function as declared in swephexp.h:757
func SetSidMode(sidMode int, t0 float64, ayanT0 float64) {
	if !isFinite(t0) || !isFinite(ayanT0) {
		return
	}
	goseMutex.Lock()
	syncTLS()
	C.swe_set_sid_mode(C.int32(sidMode), C.double(t0), C.double(ayanT0))
	recordSidModeLocked(sidMode, t0, ayanT0)
	goseMutex.Unlock()
}

// GetAyanamsaEx function as declared in swephexp.h:760
func GetAyanamsaEx(tjdEt float64, iflag int, daya []float64, serr []byte) int32 {
	if !isFinite(tjdEt) {
		clearFloatSlice(daya, 1)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	goseScratch.d0 = 0
	pserr := errorBufPtr(serr)
	ret := C.swe_get_ayanamsa_ex(C.double(tjdEt), C.int32(iflag), &goseScratch.d0, pserr)
	if len(daya) > 0 {
		daya[0] = float64(goseScratch.d0)
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// GetAyanamsaExUt function as declared in swephexp.h:761
func GetAyanamsaExUt(tjdUt float64, iflag int, daya []float64, serr []byte) int32 {
	if !isFinite(tjdUt) {
		clearFloatSlice(daya, 1)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	goseScratch.d0 = 0
	pserr := errorBufPtr(serr)
	ret := C.swe_get_ayanamsa_ex_ut(C.double(tjdUt), C.int32(iflag), &goseScratch.d0, pserr)
	if len(daya) > 0 {
		daya[0] = float64(goseScratch.d0)
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// GetAyanamsa function as declared in swephexp.h:762
func GetAyanamsa(tjdEt float64) float64 {
	if !isFinite(tjdEt) {
		return 0
	}
	goseMutex.Lock()
	syncTLS()
	ret := C.swe_get_ayanamsa(C.double(tjdEt))
	goseMutex.Unlock()
	return float64(ret)
}

// GetAyanamsaUt function as declared in swephexp.h:763
func GetAyanamsaUt(tjdUt float64) float64 {
	if !isFinite(tjdUt) {
		return 0
	}
	goseMutex.Lock()
	syncTLS()
	ret := C.swe_get_ayanamsa_ut(C.double(tjdUt))
	goseMutex.Unlock()
	return float64(ret)
}

// GetAyanamsaName function as declared in swephexp.h:766.
// Pure-Go implementation matching swe_get_ayanamsa_name in sweph.c:7485 (0 allocs, no CGo call).
func GetAyanamsaName(isidmode int32) string {
	if isidmode < 0 {
		return ""
	}
	idx := isidmode % SeSidbits
	if int(idx) < len(ayanamsaNames) {
		return ayanamsaNames[idx]
	}
	return ""
}

// GetCurrentFileData function as declared in swephexp.h:767
func GetCurrentFileData(ifno int, tfstart []float64, tfend []float64, denum []int32) string {
	goseMutex.Lock()
	syncTLS()
	goseScratch.d0 = 0
	goseScratch.d1 = 0
	goseScratch.ci0 = 0
	ret := C.swe_get_current_file_data(C.int(ifno), &goseScratch.d0, &goseScratch.d1, &goseScratch.ci0)
	if len(tfstart) > 0 {
		tfstart[0] = float64(goseScratch.d0)
	}
	if len(tfend) > 0 {
		tfend[0] = float64(goseScratch.d1)
	}
	if len(denum) > 0 {
		denum[0] = int32(goseScratch.ci0)
	}
	s := cCharToString(ret)
	goseMutex.Unlock()
	return s
}

// DateConversion function as declared in swephexp.h:775
func DateConversion(y int, m int, d int, utime float64, c byte, tjd []float64) int32 {
	if !isFinite(utime) {
		clearFloatSlice(tjd, 1)
		return Err
	}
	gregflag := int32(SeJulCal)
	if c == 'g' {
		gregflag = SeGregCal
	}
	jd := Julday(y, m, d, utime, gregflag)
	ryear, rmon, rday, _ := revjulCore(jd, int(gregflag))
	if len(tjd) > 0 {
		tjd[0] = jd
	}
	if rmon == m && rday == d && ryear == y {
		return Ok
	}
	return Err
}

// Julday function as declared in swephexp.h:781
func Julday(year int, month int, day int, hour float64, gregflag int32) float64 {
	u := float64(year)
	if month < 3 {
		u -= 1.0
	}
	u0 := u + 4712.0
	u1 := float64(month) + 1.0
	if u1 < 4.0 {
		u1 += 12.0
	}
	jd := math.Floor(u0*365.25) + math.Floor(30.6*u1+0.000001) + float64(day) + hour/24.0 - 63.5
	if gregflag == SeGregCal {
		u2 := math.Floor(math.Abs(u)/100.0) - math.Floor(math.Abs(u)/400.0)
		if u < 0.0 {
			u2 = -u2
		}
		jd = jd - u2 + 2.0
		if (u < 0.0) && (u/100.0 == math.Floor(u/100.0)) && (u/400.0 != math.Floor(u/400.0)) {
			jd -= 1.0
		}
	}
	return jd
}

func revjulCore(jd float64, gregflag int) (jyear, jmon, jday int, jut float64) {
	u0 := jd + 32082.5
	if gregflag == SeGregCal {
		u1 := u0 + math.Floor(u0/36525.0) - math.Floor(u0/146100.0) - 38.0
		if jd >= 1830691.5 {
			u1 += 1.0
		}
		u0 = u0 + math.Floor(u1/36525.0) - math.Floor(u1/146100.0) - 38.0
	}
	u2 := math.Floor(u0 + 123.0)
	u3 := math.Floor((u2 - 122.2) / 365.25)
	u4 := math.Floor((u2 - math.Floor(365.25*u3)) / 30.6001)
	jmon = int(u4 - 1.0)
	if jmon > 12 {
		jmon -= 12
	}
	jday = int(u2 - math.Floor(365.25*u3) - math.Floor(30.6001*u4))
	jyear = int(u3 + math.Floor((u4-2.0)/12.0) - 4800.0)
	jut = (jd - math.Floor(jd+0.5) + 0.5) * 24.0
	return jyear, jmon, jday, jut
}

// Revjul function as declared in swephexp.h:785
func Revjul(jd float64, gregflag int, jyear []int, jmon []int, jday []int, jut []float64) {
	if !isFinite(jd) {
		if len(jyear) > 0 {
			jyear[0] = 0
		}
		if len(jmon) > 0 {
			jmon[0] = 0
		}
		if len(jday) > 0 {
			jday[0] = 0
		}
		if len(jut) > 0 {
			jut[0] = 0
		}
		return
	}
	y, m, d, ut := revjulCore(jd, gregflag)
	if len(jyear) > 0 {
		jyear[0] = y
	}
	if len(jmon) > 0 {
		jmon[0] = m
	}
	if len(jday) > 0 {
		jday[0] = d
	}
	if len(jut) > 0 {
		jut[0] = ut
	}
}

// UtcToJd function as declared in swephexp.h:790
func UtcToJd(iyear int, imonth int, iday int, ihour int, imin int, dsec float64, gregflag int, dret []float64, serr []byte) int32 {
	if !isFinite(dsec) {
		clearFloatSlice(dret, 2)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	pdret := doubleOutputPtr(dret, 2, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_utc_to_jd(C.int32(iyear), C.int32(imonth), C.int32(iday), C.int32(ihour), C.int32(imin), C.double(dsec), C.int32(gregflag), pdret, pserr)
	copyDoubleOutput(dret, 2, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// JdetToUtc function as declared in swephexp.h:795
func JdetToUtc(tjdEt float64, gregflag int, iyear []int, imonth []int, iday []int, ihour []int, imin []int, dsec []float64) {
	if !isFinite(tjdEt) {
		if len(iyear) > 0 {
			iyear[0] = 0
		}
		if len(imonth) > 0 {
			imonth[0] = 0
		}
		if len(iday) > 0 {
			iday[0] = 0
		}
		if len(ihour) > 0 {
			ihour[0] = 0
		}
		if len(imin) > 0 {
			imin[0] = 0
		}
		if len(dsec) > 0 {
			dsec[0] = 0
		}
		return
	}
	goseMutex.Lock()
	syncTLS()
	goseScratch.i0, goseScratch.i1, goseScratch.i2, goseScratch.i3, goseScratch.i4 = 0, 0, 0, 0, 0
	goseScratch.d0 = 0
	C.swe_jdet_to_utc(C.double(tjdEt), C.int32(gregflag), &goseScratch.i0, &goseScratch.i1, &goseScratch.i2, &goseScratch.i3, &goseScratch.i4, &goseScratch.d0)
	if len(iyear) > 0 {
		iyear[0] = int(goseScratch.i0)
	}
	if len(imonth) > 0 {
		imonth[0] = int(goseScratch.i1)
	}
	if len(iday) > 0 {
		iday[0] = int(goseScratch.i2)
	}
	if len(ihour) > 0 {
		ihour[0] = int(goseScratch.i3)
	}
	if len(imin) > 0 {
		imin[0] = int(goseScratch.i4)
	}
	if len(dsec) > 0 {
		dsec[0] = float64(goseScratch.d0)
	}
	goseMutex.Unlock()
}

// Jdut1ToUtc function as declared in swephexp.h:800
func Jdut1ToUtc(tjdUt float64, gregflag int, iyear []int, imonth []int, iday []int, ihour []int, imin []int, dsec []float64) {
	if !isFinite(tjdUt) {
		if len(iyear) > 0 {
			iyear[0] = 0
		}
		if len(imonth) > 0 {
			imonth[0] = 0
		}
		if len(iday) > 0 {
			iday[0] = 0
		}
		if len(ihour) > 0 {
			ihour[0] = 0
		}
		if len(imin) > 0 {
			imin[0] = 0
		}
		if len(dsec) > 0 {
			dsec[0] = 0
		}
		return
	}
	goseMutex.Lock()
	syncTLS()
	goseScratch.i0, goseScratch.i1, goseScratch.i2, goseScratch.i3, goseScratch.i4 = 0, 0, 0, 0, 0
	goseScratch.d0 = 0
	C.swe_jdut1_to_utc(C.double(tjdUt), C.int32(gregflag), &goseScratch.i0, &goseScratch.i1, &goseScratch.i2, &goseScratch.i3, &goseScratch.i4, &goseScratch.d0)
	if len(iyear) > 0 {
		iyear[0] = int(goseScratch.i0)
	}
	if len(imonth) > 0 {
		imonth[0] = int(goseScratch.i1)
	}
	if len(iday) > 0 {
		iday[0] = int(goseScratch.i2)
	}
	if len(ihour) > 0 {
		ihour[0] = int(goseScratch.i3)
	}
	if len(imin) > 0 {
		imin[0] = int(goseScratch.i4)
	}
	if len(dsec) > 0 {
		dsec[0] = float64(goseScratch.d0)
	}
	goseMutex.Unlock()
}

// UtcTimeZone function as declared in swephexp.h:805
func UtcTimeZone(iyear int, imonth int, iday int, ihour int, imin int, dsec float64, dTimezone float64, iyearOut []int, imonthOut []int, idayOut []int, ihourOut []int, iminOut []int, dsecOut []float64) {
	if !isFinite(dsec) || !isFinite(dTimezone) {
		return
	}
	haveLeapsec := false
	if dsec >= 60.0 {
		haveLeapsec = true
		dsec -= 1.0
	}
	dhour := float64(ihour) + float64(imin)/60.0 + dsec/3600.0
	tjd := Julday(iyear, imonth, iday, 0, SeGregCal)
	dhour -= dTimezone
	if dhour < 0.0 {
		tjd -= 1.0
		dhour += 24.0
	}
	if dhour >= 24.0 {
		tjd += 1.0
		dhour -= 24.0
	}
	yOut, mOut, dOut, _ := revjulCore(tjd+0.001, SeGregCal)
	hOut := int(dhour)
	d := (dhour - float64(hOut)) * 60.0
	minOut := int(d)
	secOut := (d - float64(minOut)) * 60.0
	if haveLeapsec {
		secOut += 1.0
	}
	if len(iyearOut) > 0 {
		iyearOut[0] = yOut
	}
	if len(imonthOut) > 0 {
		imonthOut[0] = mOut
	}
	if len(idayOut) > 0 {
		idayOut[0] = dOut
	}
	if len(ihourOut) > 0 {
		ihourOut[0] = hOut
	}
	if len(iminOut) > 0 {
		iminOut[0] = minOut
	}
	if len(dsecOut) > 0 {
		dsecOut[0] = secOut
	}
}

// Houses function as declared in swephexp.h:816
func Houses(tjdUt float64, geolat float64, geolon float64, hsys int, cusps []float64, ascmc []float64) int32 {
	minCusps := houseCuspsMinLen(hsys)
	if !isFinite(tjdUt) || !isFinite(geolat) || !isFinite(geolon) || !isFiniteSlice(ascmc, 10) {
		clearFloatSlice(cusps, minCusps)
		clearFloatSlice(ascmc, 10)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	pcusps := doubleOutputPtr(cusps, minCusps, goseScratch.out1[:])
	pascmc := doubleInOutPtr(ascmc, 10, goseScratch.out2[:])
	ret := C.swe_houses(C.double(tjdUt), C.double(geolat), C.double(geolon), C.int(hsys), pcusps, pascmc)
	copyDoubleOutput(cusps, minCusps, goseScratch.out1[:])
	copyDoubleOutput(ascmc, 10, goseScratch.out2[:])
	goseMutex.Unlock()
	return int32(ret)
}

// HousesEx function as declared in swephexp.h:820
func HousesEx(tjdUt float64, iflag int, geolat float64, geolon float64, hsys int, cusps []float64, ascmc []float64) int32 {
	minCusps := houseCuspsMinLen(hsys)
	if !isFinite(tjdUt) || !isFinite(geolat) || !isFinite(geolon) || !isFiniteSlice(ascmc, 10) {
		clearFloatSlice(cusps, minCusps)
		clearFloatSlice(ascmc, 10)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	pcusps := doubleOutputPtr(cusps, minCusps, goseScratch.out1[:])
	pascmc := doubleInOutPtr(ascmc, 10, goseScratch.out2[:])
	ret := C.swe_houses_ex(C.double(tjdUt), C.int32(iflag), C.double(geolat), C.double(geolon), C.int(hsys), pcusps, pascmc)
	copyDoubleOutput(cusps, minCusps, goseScratch.out1[:])
	copyDoubleOutput(ascmc, 10, goseScratch.out2[:])
	goseMutex.Unlock()
	return int32(ret)
}

// HousesEx2 function as declared in swephexp.h:824
func HousesEx2(tjdUt float64, iflag int, geolat float64, geolon float64, hsys int, cusps []float64, ascmc []float64, cuspSpeed []float64, ascmcSpeed []float64, serr []byte) int32 {
	minCusps := houseCuspsMinLen(hsys)
	if !isFinite(tjdUt) || !isFinite(geolat) || !isFinite(geolon) || !isFiniteSlice(ascmc, 10) {
		clearFloatSlice(cusps, minCusps)
		clearFloatSlice(ascmc, 10)
		clearFloatSlice(cuspSpeed, minCusps)
		clearFloatSlice(ascmcSpeed, 10)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	pcusps := doubleOutputPtr(cusps, minCusps, goseScratch.out1[:])
	pascmc := doubleInOutPtr(ascmc, 10, goseScratch.out2[:])
	var pcuspSpeed *C.double
	if len(cuspSpeed) > 0 {
		pcuspSpeed = doubleOutputPtr(cuspSpeed, minCusps, goseScratch.out3[:])
	}
	var pascmcSpeed *C.double
	if len(ascmcSpeed) > 0 {
		pascmcSpeed = doubleOutputPtr(ascmcSpeed, 10, goseScratch.out4[:])
	}
	pserr := errorBufPtr(serr)
	ret := C.swe_houses_ex2(C.double(tjdUt), C.int32(iflag), C.double(geolat), C.double(geolon), C.int(hsys), pcusps, pascmc, pcuspSpeed, pascmcSpeed, pserr)
	copyDoubleOutput(cusps, minCusps, goseScratch.out1[:])
	copyDoubleOutput(ascmc, 10, goseScratch.out2[:])
	copyDoubleOutput(cuspSpeed, minCusps, goseScratch.out3[:])
	copyDoubleOutput(ascmcSpeed, 10, goseScratch.out4[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// HousesArmc function as declared in swephexp.h:828
func HousesArmc(armc float64, geolat float64, eps float64, hsys int, cusps []float64, ascmc []float64) int32 {
	minCusps := houseCuspsMinLen(hsys)
	if !isFinite(armc) || !isFinite(geolat) || !isFinite(eps) || !isFiniteSlice(ascmc, 10) {
		clearFloatSlice(cusps, minCusps)
		clearFloatSlice(ascmc, 10)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	pcusps := doubleOutputPtr(cusps, minCusps, goseScratch.out1[:])
	pascmc := doubleInOutPtr(ascmc, 10, goseScratch.out2[:])
	ret := C.swe_houses_armc(C.double(armc), C.double(geolat), C.double(eps), C.int(hsys), pcusps, pascmc)
	copyDoubleOutput(cusps, minCusps, goseScratch.out1[:])
	copyDoubleOutput(ascmc, 10, goseScratch.out2[:])
	goseMutex.Unlock()
	return int32(ret)
}

// HousesArmcEx2 function as declared in swephexp.h:832
func HousesArmcEx2(armc float64, geolat float64, eps float64, hsys int, cusps []float64, ascmc []float64, cuspSpeed []float64, ascmcSpeed []float64, serr []byte) int32 {
	minCusps := houseCuspsMinLen(hsys)
	if !isFinite(armc) || !isFinite(geolat) || !isFinite(eps) || !isFiniteSlice(ascmc, 10) {
		clearFloatSlice(cusps, minCusps)
		clearFloatSlice(ascmc, 10)
		clearFloatSlice(cuspSpeed, minCusps)
		clearFloatSlice(ascmcSpeed, 10)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	pcusps := doubleOutputPtr(cusps, minCusps, goseScratch.out1[:])
	pascmc := doubleInOutPtr(ascmc, 10, goseScratch.out2[:])
	var pcuspSpeed *C.double
	if len(cuspSpeed) > 0 {
		pcuspSpeed = doubleOutputPtr(cuspSpeed, minCusps, goseScratch.out3[:])
	}
	var pascmcSpeed *C.double
	if len(ascmcSpeed) > 0 {
		pascmcSpeed = doubleOutputPtr(ascmcSpeed, 10, goseScratch.out4[:])
	}
	pserr := errorBufPtr(serr)
	ret := C.swe_houses_armc_ex2(C.double(armc), C.double(geolat), C.double(eps), C.int(hsys), pcusps, pascmc, pcuspSpeed, pascmcSpeed, pserr)
	copyDoubleOutput(cusps, minCusps, goseScratch.out1[:])
	copyDoubleOutput(ascmc, 10, goseScratch.out2[:])
	copyDoubleOutput(cuspSpeed, minCusps, goseScratch.out3[:])
	copyDoubleOutput(ascmcSpeed, 10, goseScratch.out4[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// HousePos function as declared in swephexp.h:836
func HousePos(armc float64, geolat float64, eps float64, hsys int, xpin []float64, serr []byte) float64 {
	if !isFinite(armc) || !isFinite(geolat) || !isFinite(eps) || !isFiniteSlice(xpin, 2) {
		writeErrorString(serr, errNonFiniteInput)
		return 0
	}
	goseMutex.Lock()
	syncTLS()
	pxpin := doubleInputPtr(xpin, 2, goseScratch.in1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_house_pos(C.double(armc), C.double(geolat), C.double(eps), C.int(hsys), pxpin, pserr)
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return float64(ret)
}

// HouseName function as declared in swephexp.h:839.
// Pure-Go implementation matching swe_house_name in swehouse.c:1207 without C toupper(int) UB or CGo overhead.
func HouseName(hsys int32) *byte {
	h := hsys
	if h != 'i' && h >= 'a' && h <= 'z' {
		h -= 'a' - 'A'
	}
	switch h {
	case 'A', 'E':
		return &hnameEqual[0]
	case 'B':
		return &hnameAlcabitius[0]
	case 'C':
		return &hnameCampanus[0]
	case 'D':
		return &hnameEqualMC[0]
	case 'F':
		return &hnameCarter[0]
	case 'G':
		return &hnameGauquelin[0]
	case 'H':
		return &hnameHorizon[0]
	case 'I':
		return &hnameSunshine[0]
	case 'i':
		return &hnameSunshineAlt[0]
	case 'J':
		return &hnameSavardA[0]
	case 'K':
		return &hnameKoch[0]
	case 'L':
		return &hnamePullenSD[0]
	case 'M':
		return &hnameMorinus[0]
	case 'N':
		return &hnameEqualAries[0]
	case 'O':
		return &hnamePorphyry[0]
	case 'Q':
		return &hnamePullenSR[0]
	case 'R':
		return &hnameRegiomont[0]
	case 'S':
		return &hnameSripati[0]
	case 'T':
		return &hnamePolichPage[0]
	case 'U':
		return &hnameKrusinski[0]
	case 'V':
		return &hnameVehlow[0]
	case 'W':
		return &hnameWholeSign[0]
	case 'X':
		return &hnameAxial[0]
	case 'Y':
		return &hnameAPC[0]
	default:
		return &hnamePlacidus[0]
	}
}

// GauquelinSector function as declared in swephexp.h:847
func GauquelinSector(tUt float64, ipl int, starname []byte, iflag int, imeth int, geopos []float64, atpress float64, attemp float64, dgsect []float64, serr []byte) int32 {
	if !isFinite(tUt) || !isFinite(atpress) || !isFinite(attemp) || !isFiniteSlice(geopos, 3) {
		clearFloatSlice(dgsect, 1)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cstarname, starActive, hasOutSpace := optionalStarInOutPtr(starname)
	cgeopos := doubleInputPtr(geopos, 3, goseScratch.in1[:])
	goseScratch.d0 = 0
	pserr := errorBufPtr(serr)
	ret := C.swe_gauquelin_sector(C.double(tUt), C.int32(ipl), cstarname, C.int32(iflag), C.int32(imeth), cgeopos, C.double(atpress), C.double(attemp), &goseScratch.d0, pserr)
	if imeth >= 2 && imeth <= 5 {
		recordImplicitTopo(geopos)
	}
	if starActive && ret >= 0 {
		copyStarOut(starname, hasOutSpace)
	}
	if len(dgsect) > 0 {
		dgsect[0] = float64(goseScratch.d0)
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// SolEclipseWhere function as declared in swephexp.h:851
func SolEclipseWhere(tjd float64, ifl int, geopos []float64, attr []float64, serr []byte) int32 {
	if !isFinite(tjd) {
		clearFloatSlice(geopos, 2)
		clearFloatSlice(attr, 20)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cgeopos := doubleOutputPtr(geopos, 2, goseScratch.out1[:])
	cattr := doubleOutputPtr(attr, 20, goseScratch.out2[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_sol_eclipse_where(C.double(tjd), C.int32(ifl), cgeopos, cattr, pserr)
	copyDoubleOutput(geopos, 2, goseScratch.out1[:])
	copyDoubleOutput(attr, 20, goseScratch.out2[:])
	if ret >= 0 && goseTLSEnabled {
		var gp [3]float64
		if len(geopos) >= 2 {
			gp[0], gp[1] = geopos[0], geopos[1]
		} else {
			gp[0], gp[1] = goseScratch.out1[0], goseScratch.out1[1]
		}
		recordImplicitTopo(gp[:])
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// LunOccultWhere function as declared in swephexp.h:853
func LunOccultWhere(tjd float64, ipl int, starname []byte, ifl int, geopos []float64, attr []float64, serr []byte) int32 {
	if !isFinite(tjd) {
		clearFloatSlice(geopos, 2)
		clearFloatSlice(attr, 20)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cstarname, starActive, hasOutSpace := optionalStarInOutPtr(starname)
	cgeopos := doubleOutputPtr(geopos, 2, goseScratch.out1[:])
	cattr := doubleOutputPtr(attr, 20, goseScratch.out2[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_lun_occult_where(C.double(tjd), C.int32(ipl), cstarname, C.int32(ifl), cgeopos, cattr, pserr)
	if starActive && ret >= 0 {
		copyStarOut(starname, hasOutSpace)
	}
	copyDoubleOutput(geopos, 2, goseScratch.out1[:])
	copyDoubleOutput(attr, 20, goseScratch.out2[:])
	if ret >= 0 && goseTLSEnabled {
		var gp [3]float64
		if len(geopos) >= 2 {
			gp[0], gp[1] = geopos[0], geopos[1]
		} else {
			gp[0], gp[1] = goseScratch.out1[0], goseScratch.out1[1]
		}
		recordImplicitTopo(gp[:])
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// SolEclipseHow function as declared in swephexp.h:856
func SolEclipseHow(tjd float64, ifl int, geopos []float64, attr []float64, serr []byte) int32 {
	if !isFinite(tjd) || !isFiniteSlice(geopos, 3) {
		clearFloatSlice(attr, 20)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cgeopos := doubleInputPtr(geopos, 3, goseScratch.in1[:])
	cattr := doubleOutputPtr(attr, 20, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_sol_eclipse_how(C.double(tjd), C.int32(ifl), cgeopos, cattr, pserr)
	if ret >= 0 {
		recordImplicitTopo(geopos)
	}
	copyDoubleOutput(attr, 20, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// SolEclipseWhenLoc function as declared in swephexp.h:859
func SolEclipseWhenLoc(tjdStart float64, ifl int, geopos []float64, tret []float64, attr []float64, backward int, serr []byte) int32 {
	if !isFinite(tjdStart) || !isFiniteSlice(geopos, 3) {
		clearFloatSlice(tret, 10)
		clearFloatSlice(attr, 20)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cgeopos := doubleInputPtr(geopos, 3, goseScratch.in1[:])
	ctret := doubleOutputPtr(tret, 10, goseScratch.out1[:])
	cattr := doubleOutputPtr(attr, 20, goseScratch.out2[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_sol_eclipse_when_loc(C.double(tjdStart), C.int32(ifl), cgeopos, ctret, cattr, C.int32(backward), pserr)
	if ret >= 0 {
		recordImplicitTopo(geopos)
	}
	copyDoubleOutput(tret, 10, goseScratch.out1[:])
	copyDoubleOutput(attr, 20, goseScratch.out2[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// LunOccultWhenLoc function as declared in swephexp.h:861
func LunOccultWhenLoc(tjdStart float64, ipl int, starname []byte, ifl int, geopos []float64, tret []float64, attr []float64, backward int, serr []byte) int32 {
	if !isFinite(tjdStart) || !isFiniteSlice(geopos, 3) {
		clearFloatSlice(tret, 10)
		clearFloatSlice(attr, 20)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cstarname, starActive, hasOutSpace := optionalStarInOutPtr(starname)
	cgeopos := doubleInputPtr(geopos, 3, goseScratch.in1[:])
	ctret := doubleOutputPtr(tret, 10, goseScratch.out1[:])
	cattr := doubleOutputPtr(attr, 20, goseScratch.out2[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_lun_occult_when_loc(C.double(tjdStart), C.int32(ipl), cstarname, C.int32(ifl), cgeopos, ctret, cattr, C.int32(backward), pserr)
	if ret >= 0 {
		recordImplicitTopo(geopos)
		if starActive {
			copyStarOut(starname, hasOutSpace)
		}
	}
	copyDoubleOutput(tret, 10, goseScratch.out1[:])
	copyDoubleOutput(attr, 20, goseScratch.out2[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// SolEclipseWhenGlob function as declared in swephexp.h:865
func SolEclipseWhenGlob(tjdStart float64, ifl int, ifltype int, tret []float64, backward int, serr []byte) int32 {
	if !isFinite(tjdStart) {
		clearFloatSlice(tret, 10)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	ctret := doubleOutputPtr(tret, 10, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_sol_eclipse_when_glob(C.double(tjdStart), C.int32(ifl), C.int32(ifltype), ctret, C.int32(backward), pserr)
	copyDoubleOutput(tret, 10, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// LunOccultWhenGlob function as declared in swephexp.h:869
func LunOccultWhenGlob(tjdStart float64, ipl int, starname []byte, ifl int, ifltype int, tret []float64, backward int, serr []byte) int32 {
	if !isFinite(tjdStart) {
		clearFloatSlice(tret, 10)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cstarname, starActive, hasOutSpace := optionalStarInOutPtr(starname)
	ctret := doubleOutputPtr(tret, 10, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_lun_occult_when_glob(C.double(tjdStart), C.int32(ipl), cstarname, C.int32(ifl), C.int32(ifltype), ctret, C.int32(backward), pserr)
	if starActive && ret >= 0 {
		copyStarOut(starname, hasOutSpace)
	}
	copyDoubleOutput(tret, 10, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// LunEclipseHow function as declared in swephexp.h:873
func LunEclipseHow(tjdUt float64, ifl int, geopos []float64, attr []float64, serr []byte) int32 {
	if !isFinite(tjdUt) || !isFiniteSlice(geopos, 3) {
		clearFloatSlice(attr, 20)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cgeopos := doubleInputPtr(geopos, 3, goseScratch.in1[:])
	cattr := doubleOutputPtr(attr, 20, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_lun_eclipse_how(C.double(tjdUt), C.int32(ifl), cgeopos, cattr, pserr)
	if ret >= 0 {
		recordImplicitTopo(geopos)
	}
	copyDoubleOutput(attr, 20, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// LunEclipseWhen function as declared in swephexp.h:880
func LunEclipseWhen(tjdStart float64, ifl int, ifltype int, tret []float64, backward int, serr []byte) int32 {
	if !isFinite(tjdStart) {
		clearFloatSlice(tret, 10)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	ctret := doubleOutputPtr(tret, 10, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_lun_eclipse_when(C.double(tjdStart), C.int32(ifl), C.int32(ifltype), ctret, C.int32(backward), pserr)
	copyDoubleOutput(tret, 10, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// LunEclipseWhenLoc function as declared in swephexp.h:883
func LunEclipseWhenLoc(tjdStart float64, ifl int, geopos []float64, tret []float64, attr []float64, backward int, serr []byte) int32 {
	if !isFinite(tjdStart) || !isFiniteSlice(geopos, 3) {
		clearFloatSlice(tret, 10)
		clearFloatSlice(attr, 20)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cgeopos := doubleInputPtr(geopos, 3, goseScratch.in1[:])
	ctret := doubleOutputPtr(tret, 10, goseScratch.out1[:])
	cattr := doubleOutputPtr(attr, 20, goseScratch.out2[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_lun_eclipse_when_loc(C.double(tjdStart), C.int32(ifl), cgeopos, ctret, cattr, C.int32(backward), pserr)
	if ret >= 0 {
		recordImplicitTopo(geopos)
	}
	copyDoubleOutput(tret, 10, goseScratch.out1[:])
	copyDoubleOutput(attr, 20, goseScratch.out2[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// Pheno function as declared in swephexp.h:887
func Pheno(tjd float64, ipl int, iflag int, attr []float64, serr []byte) int32 {
	if !isFinite(tjd) {
		clearFloatSlice(attr, 20)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cattr := doubleOutputPtr(attr, 20, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_pheno(C.double(tjd), C.int32(ipl), C.int32(iflag), cattr, pserr)
	copyDoubleOutput(attr, 20, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// PhenoUt function as declared in swephexp.h:889
func PhenoUt(tjdUt float64, ipl int, iflag int, attr []float64, serr []byte) int32 {
	if !isFinite(tjdUt) {
		clearFloatSlice(attr, 20)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cattr := doubleOutputPtr(attr, 20, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_pheno_ut(C.double(tjdUt), C.int32(ipl), C.int32(iflag), cattr, pserr)
	copyDoubleOutput(attr, 20, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// Refrac function as declared in swephexp.h:891.
// Pure-Go implementation matching swe_refrac in swecl.c:2887 (lock-free, 0 allocs, no CGo call).
func Refrac(inalt float64, atpress float64, attemp float64, calcFlag int32) float64 {
	ptFactor := atpress / 1010.0 * 283.0 / (273.0 + attemp)
	if calcFlag == SeTrueToApp {
		trualt := inalt
		var refr float64
		if trualt > 15.0 {
			a := math.Tan((90.0 - trualt) * Degtorad)
			refr = (58.276*a - 0.0824*a*a*a) * ptFactor / 3600.0
		} else if trualt > -5.0 {
			a := trualt + 10.3/(trualt+5.11)
			if a+1e-10 >= 90.0 {
				refr = 0
			} else {
				refr = 1.02 / math.Tan(a*Degtorad)
			}
			refr *= ptFactor / 60.0
		}
		appalt := trualt
		if appalt+refr > 0 {
			appalt += refr
		}
		return appalt
	}
	appalt := inalt
	a := appalt + 7.31/(appalt+4.4)
	var refr float64
	if a+1e-10 >= 90.0 {
		refr = 0
	} else {
		refr = 1.00 / math.Tan(a*Degtorad)
		refr -= 0.06 * math.Sin(14.7*refr+13.0)
	}
	refr *= ptFactor / 60.0
	trualt := appalt
	if appalt-refr > 0 {
		trualt = appalt - refr
	}
	return trualt
}

func calcAstronomicalRefr(inalt, atpress, attemp float64) float64 {
	var r float64
	if inalt > 17.904104638432 {
		r = 0.97 / math.Tan(inalt*Degtorad)
	} else {
		r = (34.46 + 4.23*inalt + 0.004*inalt*inalt) / (1.0 + 0.505*inalt + 0.0845*inalt*inalt)
	}
	return ((atpress - 80.0) / 930.0 / (1.0 + 0.00008*(r+39.0)*(attemp-10.0)) * r) / 60.0
}

func calcDip(geoalt, atpress, attemp, lapseRate float64) float64 {
	krefr := (0.0342 + lapseRate) / (0.154 * 0.0238)
	d := 1.0 - 1.8480*krefr*atpress/(273.15+attemp)/(273.15+attemp)
	return -180.0 / Pi * math.Acos(1.0/(1.0+geoalt/EarthRadius)) * math.Sqrt(d)
}

// RefracExtended function as declared in swephexp.h:893.
// Pure-Go implementation matching swe_refrac_extended in swecl.c:3035 (lock-free, 0 allocs, no CGo call).
func RefracExtended(inalt float64, geoalt float64, atpress float64, attemp float64, lapseRate float64, calcFlag int, dret []float64) float64 {
	dip := calcDip(geoalt, atpress, attemp, lapseRate)
	if inalt > 90.0 {
		inalt = 180.0 - inalt
	}
	var out [4]float64
	var result float64
	if calcFlag == SeTrueToApp {
		if inalt < -10.0 {
			out = [4]float64{inalt, inalt, 0, dip}
			result = inalt
		} else {
			y := inalt
			var D, yy0, D0 float64
			for i := 0; i < 5; i++ {
				D = calcAstronomicalRefr(y, atpress, attemp)
				N := y - yy0
				yy0 = D - D0 - N
				if N != 0.0 && yy0 != 0.0 {
					N = y - N*(inalt+D-y)/yy0
				} else {
					N = inalt + D
				}
				yy0 = y
				D0 = D
				y = N
			}
			refr := D
			if inalt+refr < dip {
				out = [4]float64{inalt, inalt, 0, dip}
				result = inalt
			} else {
				out = [4]float64{inalt, inalt + refr, refr, dip}
				result = inalt + refr
			}
		}
	} else {
		refr := calcAstronomicalRefr(inalt, atpress, attemp)
		trualt := inalt - refr
		if inalt > dip {
			out = [4]float64{trualt, inalt, refr, dip}
		} else {
			out = [4]float64{inalt, inalt, 0, dip}
		}
		if inalt >= dip {
			result = trualt
		} else {
			result = inalt
		}
	}
	if len(dret) > 0 {
		copy(dret, out[:])
	}
	return result
}

// SetLapseRate function as declared in swephexp.h:895
func SetLapseRate(lapseRate float64) {
	if !isFinite(lapseRate) {
		return
	}
	goseMutex.Lock()
	syncTLS()
	C.swe_set_lapse_rate(C.double(lapseRate))
	recordLapseRateLocked(lapseRate)
	goseMutex.Unlock()
}

// Azalt function as declared in swephexp.h:897
func Azalt(tjdUt float64, calcFlag int, geopos []float64, atpress float64, attemp float64, xin []float64, xaz []float64) {
	if !isFinite(tjdUt) || !isFinite(atpress) || !isFinite(attemp) || !isFiniteSlice(geopos, 3) || !isFiniteSlice(xin, 2) {
		clearFloatSlice(xaz, 3)
		return
	}
	goseMutex.Lock()
	syncTLS()
	cgeopos := doubleInputPtr(geopos, 3, goseScratch.in1[:])
	cxin := doubleInputPtr(xin, 2, goseScratch.in2[:])
	cxaz := doubleOutputPtr(xaz, 3, goseScratch.out1[:])
	C.swe_azalt(C.double(tjdUt), C.int32(calcFlag), cgeopos, C.double(atpress), C.double(attemp), cxin, cxaz)
	copyDoubleOutput(xaz, 3, goseScratch.out1[:])
	goseMutex.Unlock()
}

// AzaltRev function as declared in swephexp.h:906
func AzaltRev(tjdUt float64, calcFlag int, geopos []float64, xin []float64, xout []float64) {
	if !isFinite(tjdUt) || !isFiniteSlice(geopos, 2) || !isFiniteSlice(xin, 2) {
		clearFloatSlice(xout, 2)
		return
	}
	goseMutex.Lock()
	syncTLS()
	cgeopos := doubleInputPtr(geopos, 2, goseScratch.in1[:])
	cxin := doubleInputPtr(xin, 2, goseScratch.in2[:])
	cxout := doubleOutputPtr(xout, 2, goseScratch.out1[:])
	C.swe_azalt_rev(C.double(tjdUt), C.int32(calcFlag), cgeopos, cxin, cxout)
	copyDoubleOutput(xout, 2, goseScratch.out1[:])
	goseMutex.Unlock()
}

// RiseTransTrueHor function as declared in swephexp.h:913
func RiseTransTrueHor(tjdUt float64, ipl int, starname []byte, epheflag int, rsmi int, geopos []float64, atpress float64, attemp float64, horhgt float64, tret []float64, serr []byte) int32 {
	if !isFinite(tjdUt) || !isFinite(atpress) || !isFinite(attemp) || !isFinite(horhgt) || !isFiniteSlice(geopos, 3) {
		clearFloatSlice(tret, 1)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cstarname, starActive, hasOutSpace := optionalStarInOutPtr(starname)
	cgeopos := doubleInputPtr(geopos, 3, goseScratch.in1[:])
	ctret := doubleOutputPtr(tret, 1, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_rise_trans_true_hor(C.double(tjdUt), C.int32(ipl), cstarname, C.int32(epheflag), C.int32(rsmi), cgeopos, C.double(atpress), C.double(attemp), C.double(horhgt), ctret, pserr)
	if (rsmi&SeBitGeoctrNoEclLat) == 0 && ret != Err {
		recordImplicitTopo(geopos)
	}
	if starActive && ret >= 0 {
		copyStarOut(starname, hasOutSpace)
	}
	copyDoubleOutput(tret, 1, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// RiseTrans function as declared in swephexp.h:922
func RiseTrans(tjdUt float64, ipl int, starname []byte, epheflag int, rsmi int, geopos []float64, atpress float64, attemp float64, tret []float64, serr []byte) int32 {
	if !isFinite(tjdUt) || !isFinite(atpress) || !isFinite(attemp) || !isFiniteSlice(geopos, 3) {
		clearFloatSlice(tret, 1)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cstarname, starActive, hasOutSpace := optionalStarInOutPtr(starname)
	cgeopos := doubleInputPtr(geopos, 3, goseScratch.in1[:])
	ctret := doubleOutputPtr(tret, 1, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_rise_trans(C.double(tjdUt), C.int32(ipl), cstarname, C.int32(epheflag), C.int32(rsmi), cgeopos, C.double(atpress), C.double(attemp), ctret, pserr)
	if (rsmi&SeBitGeoctrNoEclLat) == 0 && ret != Err {
		recordImplicitTopo(geopos)
	}
	if starActive && ret >= 0 {
		copyStarOut(starname, hasOutSpace)
	}
	copyDoubleOutput(tret, 1, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// NodAps function as declared in swephexp.h:930
func NodAps(tjdEt float64, ipl int, iflag int, method int, xnasc []float64, xndsc []float64, xperi []float64, xaphe []float64, serr []byte) int32 {
	if !isFinite(tjdEt) {
		clearFloatSlice(xnasc, 6)
		clearFloatSlice(xndsc, 6)
		clearFloatSlice(xperi, 6)
		clearFloatSlice(xaphe, 6)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cxnasc := doubleOutputPtr(xnasc, 6, goseScratch.out1[:])
	cxndsc := doubleOutputPtr(xndsc, 6, goseScratch.out2[:])
	cxperi := doubleOutputPtr(xperi, 6, goseScratch.out3[:])
	cxaphe := doubleOutputPtr(xaphe, 6, goseScratch.out4[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_nod_aps(C.double(tjdEt), C.int32(ipl), C.int32(iflag), C.int32(method), cxnasc, cxndsc, cxperi, cxaphe, pserr)
	copyDoubleOutput(xnasc, 6, goseScratch.out1[:])
	copyDoubleOutput(xndsc, 6, goseScratch.out2[:])
	copyDoubleOutput(xperi, 6, goseScratch.out3[:])
	copyDoubleOutput(xaphe, 6, goseScratch.out4[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// NodApsUt function as declared in swephexp.h:936
func NodApsUt(tjdUt float64, ipl int, iflag int, method int, xnasc []float64, xndsc []float64, xperi []float64, xaphe []float64, serr []byte) int32 {
	if !isFinite(tjdUt) {
		clearFloatSlice(xnasc, 6)
		clearFloatSlice(xndsc, 6)
		clearFloatSlice(xperi, 6)
		clearFloatSlice(xaphe, 6)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cxnasc := doubleOutputPtr(xnasc, 6, goseScratch.out1[:])
	cxndsc := doubleOutputPtr(xndsc, 6, goseScratch.out2[:])
	cxperi := doubleOutputPtr(xperi, 6, goseScratch.out3[:])
	cxaphe := doubleOutputPtr(xaphe, 6, goseScratch.out4[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_nod_aps_ut(C.double(tjdUt), C.int32(ipl), C.int32(iflag), C.int32(method), cxnasc, cxndsc, cxperi, cxaphe, pserr)
	copyDoubleOutput(xnasc, 6, goseScratch.out1[:])
	copyDoubleOutput(xndsc, 6, goseScratch.out2[:])
	copyDoubleOutput(xperi, 6, goseScratch.out3[:])
	copyDoubleOutput(xaphe, 6, goseScratch.out4[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// GetOrbitalElements function as declared in swephexp.h:941
func GetOrbitalElements(tjdEt float64, ipl int, iflag int, dret []float64, serr []byte) int32 {
	if !isFinite(tjdEt) {
		clearFloatSlice(dret, 50)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	cdret := doubleOutputPtr(dret, 50, goseScratch.out1[:])
	pserr := errorBufPtr(serr)
	ret := C.swe_get_orbital_elements(C.double(tjdEt), C.int32(ipl), C.int32(iflag), cdret, pserr)
	copyDoubleOutput(dret, 50, goseScratch.out1[:])
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// OrbitMaxMinTrueDistance function as declared in swephexp.h:944
func OrbitMaxMinTrueDistance(tjdEt float64, ipl int, iflag int, dmax []float64, dmin []float64, dtrue []float64, serr []byte) int32 {
	if !isFinite(tjdEt) {
		clearFloatSlice(dmax, 1)
		clearFloatSlice(dmin, 1)
		clearFloatSlice(dtrue, 1)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	goseScratch.d0, goseScratch.d1, goseScratch.d2 = 0, 0, 0
	pserr := errorBufPtr(serr)
	ret := C.swe_orbit_max_min_true_distance(C.double(tjdEt), C.int32(ipl), C.int32(iflag), &goseScratch.d0, &goseScratch.d1, &goseScratch.d2, pserr)
	if len(dmax) > 0 {
		dmax[0] = float64(goseScratch.d0)
	}
	if len(dmin) > 0 {
		dmin[0] = float64(goseScratch.d1)
	}
	if len(dtrue) > 0 {
		dtrue[0] = float64(goseScratch.d2)
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// Deltat function as declared in swephexp.h:951
func Deltat(tjd float64) float64 {
	if !isFinite(tjd) {
		return 0
	}
	goseMutex.Lock()
	syncTLS()
	ret := C.swe_deltat(C.double(tjd))
	goseMutex.Unlock()
	return float64(ret)
}

// DeltatEx function as declared in swephexp.h:952
func DeltatEx(tjd float64, iflag int, serr []byte) float64 {
	if !isFinite(tjd) {
		writeErrorString(serr, errNonFiniteInput)
		return 0
	}
	goseMutex.Lock()
	syncTLS()
	pserr := errorBufPtr(serr)
	ret := C.swe_deltat_ex(C.double(tjd), C.int32(iflag), pserr)
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return float64(ret)
}

// TimeEqu function as declared in swephexp.h:955
func TimeEqu(tjd float64, te []float64, serr []byte) int32 {
	if !isFinite(tjd) {
		clearFloatSlice(te, 1)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	goseScratch.d0 = 0
	pserr := errorBufPtr(serr)
	ret := C.swe_time_equ(C.double(tjd), &goseScratch.d0, pserr)
	if len(te) > 0 {
		te[0] = float64(goseScratch.d0)
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// LmtToLat function as declared in swephexp.h:956
func LmtToLat(tjdLmt float64, geolon float64, tjdLat []float64, serr []byte) int32 {
	if !isFinite(tjdLmt) || !isFinite(geolon) {
		clearFloatSlice(tjdLat, 1)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	goseScratch.d0 = 0
	pserr := errorBufPtr(serr)
	ret := C.swe_lmt_to_lat(C.double(tjdLmt), C.double(geolon), &goseScratch.d0, pserr)
	if len(tjdLat) > 0 {
		tjdLat[0] = float64(goseScratch.d0)
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// LatToLmt function as declared in swephexp.h:957
func LatToLmt(tjdLat float64, geolon float64, tjdLmt []float64, serr []byte) int32 {
	if !isFinite(tjdLat) || !isFinite(geolon) {
		clearFloatSlice(tjdLmt, 1)
		writeErrorString(serr, errNonFiniteInput)
		return Err
	}
	goseMutex.Lock()
	syncTLS()
	goseScratch.d0 = 0
	pserr := errorBufPtr(serr)
	ret := C.swe_lat_to_lmt(C.double(tjdLat), C.double(geolon), &goseScratch.d0, pserr)
	if len(tjdLmt) > 0 {
		tjdLmt[0] = float64(goseScratch.d0)
	}
	copyErrorBuf(serr)
	goseMutex.Unlock()
	return int32(ret)
}

// Sidtime0 function as declared in swephexp.h:960
func Sidtime0(tjdUt float64, eps float64, nut float64) float64 {
	if !isFinite(tjdUt) || !isFinite(eps) || !isFinite(nut) {
		return 0
	}
	goseMutex.Lock()
	syncTLS()
	ret := C.swe_sidtime0(C.double(tjdUt), C.double(eps), C.double(nut))
	goseMutex.Unlock()
	return float64(ret)
}

// Sidtime function as declared in swephexp.h:961
func Sidtime(tjdUt float64) float64 {
	if !isFinite(tjdUt) {
		return 0
	}
	goseMutex.Lock()
	syncTLS()
	ret := C.swe_sidtime(C.double(tjdUt))
	goseMutex.Unlock()
	return float64(ret)
}

// SetInterpolateNut function as declared in swephexp.h:962
func SetInterpolateNut(doInterpolate int32) {
	goseMutex.Lock()
	syncTLS()
	C.swe_set_interpolate_nut(C.AS_BOOL(doInterpolate))
	recordInterpolateNutLocked(doInterpolate)
	goseMutex.Unlock()
}

func cartpol(x0, x1, x2 float64) (l0, l1, l2 float64) {
	if x0 == 0 && x1 == 0 && x2 == 0 {
		return 0, 0, 0
	}
	rxy := x0*x0 + x1*x1
	l2 = math.Sqrt(rxy + x2*x2)
	rxy = math.Sqrt(rxy)
	l0 = math.Atan2(x1, x0)
	if l0 < 0.0 {
		l0 += Twopi
	}
	if rxy == 0 {
		if x2 >= 0 {
			l1 = Pi / 2.0
		} else {
			l1 = -(Pi / 2.0)
		}
	} else {
		l1 = math.Atan(x2 / rxy)
	}
	return l0, l1, l2
}

// Cotrans function as declared in swephexp.h:965.
// Pure-Go implementation matching swe_cotrans in swephlib.c:224 (lock-free, 0 allocs, safe for aliased/short slices).
func Cotrans(xpo []float64, xpn []float64, eps float64) {
	var in0, in1, in2 float64
	if len(xpo) > 0 {
		in0 = xpo[0]
	}
	if len(xpo) > 1 {
		in1 = xpo[1]
	}
	if len(xpo) > 2 {
		in2 = xpo[2]
	}
	lon := in0 * Degtorad
	lat := in1 * Degtorad
	e := eps * Degtorad

	cosLat := math.Cos(lat)
	cx0 := cosLat * math.Cos(lon)
	cx1 := cosLat * math.Sin(lon)
	cx2 := math.Sin(lat)

	sinEps := math.Sin(e)
	cosEps := math.Cos(e)
	rx0 := cx0
	rx1 := cx1*cosEps + cx2*sinEps
	rx2 := -cx1*sinEps + cx2*cosEps

	l0, l1, _ := cartpol(rx0, rx1, rx2)
	out := [3]float64{l0 * Radtodeg, l1 * Radtodeg, in2}
	if len(xpn) > 0 {
		copy(xpn, out[:])
	}
}

// CotransSp function as declared in swephexp.h:966.
// Pure-Go implementation matching swe_cotrans_sp in swephlib.c:252 (lock-free, 0 allocs, safe for aliased/short slices).
func CotransSp(xpo []float64, xpn []float64, eps float64) {
	var in [6]float64
	copy(in[:], xpo)

	lon := in[0] * Degtorad
	lat := in[1] * Degtorad
	origDist := in[2]
	slon := in[3] * Degtorad
	slat := in[4] * Degtorad
	srad := in[5]
	e := eps * Degtorad

	cosLon := math.Cos(lon)
	sinLon := math.Sin(lon)
	cosLat := math.Cos(lat)
	sinLat := math.Sin(lat)

	// swi_polcart_sp with radius = 1
	cx0 := cosLat * cosLon
	cx1 := cosLat * sinLon
	cx2 := sinLat
	var cx3, cx4, cx5 float64
	if slon != 0 || slat != 0 || srad != 0 {
		rxy := math.Sqrt(cx0*cx0 + cx1*cx1)
		xx5 := srad
		xx4 := slat
		cx5 = sinLat*xx5 + cosLat*xx4
		xx3 := cosLat*xx5 - sinLat*xx4
		xx4 = slon * rxy
		cx3 = cosLon*xx3 - sinLon*xx4
		cx4 = sinLon*xx3 + cosLon*xx4
	}

	// swi_coortrf on position and speed vectors
	sinEps := math.Sin(e)
	cosEps := math.Cos(e)
	rx1 := cx1*cosEps + cx2*sinEps
	rx2 := -cx1*sinEps + cx2*cosEps
	cx1, cx2 = rx1, rx2

	rx4 := cx4*cosEps + cx5*sinEps
	rx5 := -cx4*sinEps + cx5*cosEps
	cx4, cx5 = rx4, rx5

	// swi_cartpol_sp
	var out [6]float64
	if cx0 == 0 && cx1 == 0 && cx2 == 0 {
		l0, l1, _ := cartpol(cx3, cx4, cx5)
		out[0] = l0 * Radtodeg
		out[1] = l1 * Radtodeg
	} else if cx3 == 0 && cx4 == 0 && cx5 == 0 {
		l0, l1, _ := cartpol(cx0, cx1, cx2)
		out[0] = l0 * Radtodeg
		out[1] = l1 * Radtodeg
	} else {
		rxy2 := cx0*cx0 + cx1*cx1
		rxyz := math.Sqrt(rxy2 + cx2*cx2)
		rxy := math.Sqrt(rxy2)
		l0 := math.Atan2(cx1, cx0)
		if l0 < 0.0 {
			l0 += Twopi
		}
		var l1, outLonSp, outLatSp float64
		if rxy == 0 {
			if cx2 >= 0 {
				l1 = Pi / 2.0
			} else {
				l1 = -(Pi / 2.0)
			}
		} else {
			l1 = math.Atan(cx2 / rxy)
			cLon := cx0 / rxy
			sLon := cx1 / rxy
			cLat := rxy / rxyz
			sLat := cx2 / rxyz
			ux3 := cx3*cLon + cx4*sLon
			ux4 := -cx3*sLon + cx4*cLon
			outLonSp = ux4 / rxy
			ux4 = -sLat*ux3 + cLat*cx5
			outLatSp = ux4 / rxyz
		}
		out[0] = l0 * Radtodeg
		out[1] = l1 * Radtodeg
		out[3] = outLonSp * Radtodeg
		out[4] = outLatSp * Radtodeg
	}
	out[2] = origDist
	out[5] = srad

	if len(xpn) > 0 {
		copy(xpn, out[:])
	}
}

// GetTidAcc function as declared in swephexp.h:969
func GetTidAcc() float64 {
	goseMutex.Lock()
	syncTLS()
	ret := C.swe_get_tid_acc()
	goseMutex.Unlock()
	return float64(ret)
}

// SetTidAcc function as declared in swephexp.h:970
func SetTidAcc(tAcc float64) {
	if !isFinite(tAcc) {
		return
	}
	goseMutex.Lock()
	syncTLS()
	C.swe_set_tid_acc(C.double(tAcc))
	recordTidAccLocked(tAcc)
	goseMutex.Unlock()
}

// SetDeltaTUserdef function as declared in swephexp.h:974
func SetDeltaTUserdef(dt float64) {
	if !isFinite(dt) {
		return
	}
	goseMutex.Lock()
	syncTLS()
	C.swe_set_delta_t_userdef(C.double(dt))
	recordDeltatUserdefLocked(dt)
	goseMutex.Unlock()
}

// Degnorm function as declared in swephexp.h:976
func Degnorm(x float64) float64 {
	y := math.Mod(x, 360.0)
	if math.Abs(y) < 1e-13 {
		y = 0
	}
	if y < 0.0 {
		y += 360.0
	}
	return y
}

// Radnorm function as declared in swephexp.h:977
func Radnorm(x float64) float64 {
	y := math.Mod(x, Twopi)
	if math.Abs(y) < 1e-13 {
		y = 0
	}
	if y < 0.0 {
		y += Twopi
	}
	return y
}

// RadMidp function as declared in swephexp.h:978
func RadMidp(x1 float64, x0 float64) float64 {
	return Degtorad * DegMidp(x1*Radtodeg, x0*Radtodeg)
}

// DegMidp function as declared in swephexp.h:979
func DegMidp(x1 float64, x0 float64) float64 {
	d := Difdeg2n(x1, x0)
	return Degnorm(x0 + d/2.0)
}

// SplitDeg function as declared in swephexp.h:981
func SplitDeg(ddeg float64, roundflag int, ideg []int, imin []int, isec []int, dsecfr []float64, isgn []int32) {
	if !isFinite(ddeg) {
		if len(ideg) > 0 {
			ideg[0] = 0
		}
		if len(imin) > 0 {
			imin[0] = 0
		}
		if len(isec) > 0 {
			isec[0] = 0
		}
		if len(dsecfr) > 0 {
			dsecfr[0] = 0
		}
		if len(isgn) > 0 {
			isgn[0] = 0
		}
		return
	}
	if ddeg >= 0 && (roundflag&SeSplitDegNakshatra) != 0 {
		goseMutex.Lock()
		syncTLS()
		goseScratch.i0, goseScratch.i1, goseScratch.i2, goseScratch.i3 = 0, 0, 0, 0
		goseScratch.d0 = 0
		C.swe_split_deg(C.double(ddeg), C.int32(roundflag), &goseScratch.i0, &goseScratch.i1, &goseScratch.i2, &goseScratch.d0, &goseScratch.i3)
		if len(ideg) > 0 {
			ideg[0] = int(goseScratch.i0)
		}
		if len(imin) > 0 {
			imin[0] = int(goseScratch.i1)
		}
		if len(isec) > 0 {
			isec[0] = int(goseScratch.i2)
		}
		if len(dsecfr) > 0 {
			dsecfr[0] = float64(goseScratch.d0)
		}
		if len(isgn) > 0 {
			isgn[0] = int32(goseScratch.i3)
		}
		goseMutex.Unlock()
		return
	}

	var dadd float64
	sgn := int32(1)
	if ddeg < 0 {
		sgn = -1
		ddeg = -ddeg
	}
	if (roundflag & SeSplitDegRoundDeg) != 0 {
		dadd = 0.5
	} else if (roundflag & SeSplitDegRoundMin) != 0 {
		dadd = 0.5 / 60.0
	} else if (roundflag & SeSplitDegRoundSec) != 0 {
		dadd = 0.5 / 3600.0
	}
	if (roundflag & SeSplitDegKeepDeg) != 0 {
		if int64(ddeg+dadd)-int64(ddeg) > 0 {
			dadd = 0
		}
	} else if (roundflag & SeSplitDegKeepSign) != 0 {
		if math.Mod(ddeg, 30.0)+dadd >= 30.0 {
			dadd = 0
		}
	}
	ddeg += dadd
	if (roundflag & SeSplitDegZodiacal) != 0 {
		sgn = int32(int64(ddeg / 30.0))
		if sgn == 12 {
			sgn = 0
		}
		ddeg = math.Mod(ddeg, 30.0)
	}
	degOut := int32(int64(ddeg))
	ddeg -= float64(degOut)
	minOut := int32(ddeg * 60.0)
	ddeg -= float64(minOut) / 60.0
	secOut := int32(ddeg * 3600.0)
	var secfrOut float64
	if (roundflag & (SeSplitDegRoundDeg | SeSplitDegRoundMin | SeSplitDegRoundSec)) == 0 {
		secfrOut = ddeg*3600.0 - float64(secOut)
	}
	if (roundflag & SeSplitDegRoundDeg) != 0 {
		minOut = 0
	}
	if (roundflag & (SeSplitDegRoundDeg | SeSplitDegRoundMin)) != 0 {
		secOut = 0
	}
	if len(ideg) > 0 {
		ideg[0] = int(degOut)
	}
	if len(imin) > 0 {
		imin[0] = int(minOut)
	}
	if len(isec) > 0 {
		isec[0] = int(secOut)
	}
	if len(dsecfr) > 0 {
		dsecfr[0] = secfrOut
	}
	if len(isgn) > 0 {
		isgn[0] = sgn
	}
}

func csnorm64(p int64) int32 {
	r := p % Deg360
	if r < 0 {
		r += Deg360
	}
	return int32(r)
}

// Csnorm function as declared in swephexp.h:990
func Csnorm(p int32) int32 {
	return csnorm64(int64(p))
}

// Difcsn function as declared in swephexp.h:993
func Difcsn(p1 int, p2 int32) int32 {
	return csnorm64(int64(int32(p1)) - int64(p2))
}

// Difdegn function as declared in swephexp.h:995
func Difdegn(p1 float64, p2 float64) float64 {
	return Degnorm(p1 - p2)
}

// Difcs2n function as declared in swephexp.h:998
func Difcs2n(p1 int, p2 int32) int32 {
	dif := csnorm64(int64(int32(p1)) - int64(p2))
	if dif >= Deg180 {
		return dif - Deg360
	}
	return dif
}

// Difdeg2n function as declared in swephexp.h:1000
func Difdeg2n(p1 float64, p2 float64) float64 {
	dif := Degnorm(p1 - p2)
	if dif >= 180.0 {
		return dif - 360.0
	}
	return dif
}

// Difrad2n function as declared in swephexp.h:1001
func Difrad2n(p1 float64, p2 float64) float64 {
	dif := Radnorm(p1 - p2)
	if dif >= Twopi/2.0 {
		return dif - Twopi
	}
	return dif
}

// Csroundsec function as declared in swephexp.h:1004
func Csroundsec(x int32) int32 {
	x64 := int64(x)
	t := (x64 + 50) / 100 * 100
	if t > x64 && t%Deg30 == 0 {
		t = x64 / 100 * 100
	}
	return int32(t)
}

// D2l function as declared in swephexp.h:1007
func D2l(x float64) int32 {
	if !isFinite(x) {
		return 0
	}
	if x >= 0 {
		return int32(int64(x + 0.5))
	}
	return -int32(int64(0.5 - x))
}

// DayOfWeek function as declared in swephexp.h:1010
func DayOfWeek(jd float64) int32 {
	if !isFinite(jd) {
		return 0
	}
	return int32(((int64(math.Floor(jd-2433282.0-1.5)) % 7) + 7) % 7)
}

func returnFormattedCStr(dst []byte, src []byte) *byte {
	if len(dst) == 0 {
		out := make([]byte, len(src))
		copy(out, src)
		return &out[0]
	}
	copy(dst, src)
	return &dst[0]
}

// Cs2timestr function as declared in swephexp.h:1012.
// Pure-Go implementation matching swe_cs2timestr in swephlib.c:4085 (lock-free, 0 allocs when len(a) > 0).
func Cs2timestr(t int, sep int, suppressZero int, a []byte) *byte {
	v := ((int64(int32(t)) + 50) / 100) % (24 * 3600)
	s := v % 60
	m := (v / 60) % 60
	h := (v / 3600) % 100

	var buf [9]byte
	buf[0] = byte(h/10 + '0')
	buf[1] = byte(h%10 + '0')
	buf[2] = byte(sep)
	buf[3] = byte(m/10 + '0')
	buf[4] = byte(m%10 + '0')
	if s == 0 && suppressZero != 0 {
		buf[5] = 0
		return returnFormattedCStr(a, buf[:6])
	}
	buf[5] = byte(sep)
	buf[6] = byte(s/10 + '0')
	buf[7] = byte(s%10 + '0')
	buf[8] = 0
	return returnFormattedCStr(a, buf[:9])
}

// Cs2lonlatstr function as declared in swephexp.h:1014.
// Pure-Go implementation matching swe_cs2lonlatstr in swephlib.c:4109 (lock-free, 0 allocs when len(s) > 0).
func Cs2lonlatstr(t int, pchar byte, mchar byte, s []byte) *byte {
	v := int64(int32(t))
	if v < 0 {
		pchar = mchar
		v = -v
	}
	v = (v + 50) / 100
	sec := v % 60
	min := (v / 60) % 60
	h := (v / 3600) % 1000

	buf := [10]byte{' ', ' ', ' ', pchar, byte(min/10 + '0'), byte(min%10 + '0'), 0, 0, 0, 0}
	if h > 99 {
		buf[0] = byte(h/100 + '0')
	}
	if h > 9 {
		buf[1] = byte((h%100)/10 + '0')
	}
	buf[2] = byte(h%10 + '0')

	end := 7
	if sec != 0 {
		buf[6] = '\''
		buf[7] = byte(sec/10 + '0')
		buf[8] = byte(sec%10 + '0')
		buf[9] = 0
		end = 10
	}
	start := 0
	for start < 3 && buf[start] == ' ' {
		start++
	}
	return returnFormattedCStr(s, buf[start:end])
}

func appendWidth2Int(dst []byte, v int64, zeroPad bool) []byte {
	if v < 0 {
		dst = append(dst, '-')
		v = -v
		if v >= 10 {
			dst = append(dst, byte(v/10+'0'), byte(v%10+'0'))
		} else {
			dst = append(dst, byte(v+'0'))
		}
		return dst
	}
	if v >= 10 {
		return append(dst, byte(v/10+'0'), byte(v%10+'0'))
	}
	if zeroPad {
		return append(dst, '0', byte(v+'0'))
	}
	return append(dst, ' ', byte(v+'0'))
}

// Cs2degstr function as declared in swephexp.h:1016.
// Pure-Go implementation matching swe_cs2degstr in swephlib.c:4139 (lock-free, 0 allocs when len(a) > 0).
func Cs2degstr(t int, a []byte) *byte {
	v := (int64(int32(t)) / 100) % (30 * 3600)
	s := v % 60
	m := (v / 60) % 60
	h := (v / 3600) % 100

	var raw [16]byte
	b := raw[:0]
	b = appendWidth2Int(b, h, false)
	b = append(b, 0xc2, 0xb0) // UTF-8 "°" (ODEGREE_STRING)
	b = appendWidth2Int(b, m, true)
	b = append(b, '\'')
	b = appendWidth2Int(b, s, true)
	b = append(b, 0)
	return returnFormattedCStr(a, b)
}

// --- Idiomatic High-Level Go API Helpers ---

// VersionStr returns the Swiss Ephemeris library version as a Go string (cached once at runtime, 0 allocs).
func VersionStr() string {
	versionOnce.Do(func() {
		goseMutex.Lock()
		goseScratch.spname[0] = 0
		ret := C.swe_version((*C.char)(unsafe.Pointer(&goseScratch.spname[0])))
		cachedVersionGo = cCharToString(ret)
		goseMutex.Unlock()
	})
	return cachedVersionGo
}

// GetLibraryPathStr returns the Swiss Ephemeris library path as a Go string.
func GetLibraryPathStr() string {
	goseMutex.Lock()
	goseScratch.spname[0] = 0
	ret := C.swe_get_library_path((*C.char)(unsafe.Pointer(&goseScratch.spname[0])))
	s := cCharToString(ret)
	goseMutex.Unlock()
	return s
}

// SetEphePathStr sets the ephemeris path using a Go string.
func SetEphePathStr(path string) {
	goseMutex.Lock()
	syncTLS()
	cpath := goStringInputPtr(path)
	C.swe_set_ephe_path(cpath)
	recordEphePathLocked(cpath)
	goseMutex.Unlock()
}

// SetJplFileStr sets the JPL ephemeris file name using a Go string.
func SetJplFileStr(fname string) {
	goseMutex.Lock()
	syncTLS()
	cfname := goStringInputPtr(fname)
	C.swe_set_jpl_file(cfname)
	recordJplFileLocked(cfname)
	goseMutex.Unlock()
}

// GetPlanetNameStr returns the planet name directly as a Go string.
func GetPlanetNameStr(ipl int) string {
	goseMutex.Lock()
	syncTLS()
	goseScratch.spname[0] = 0
	ret := C.swe_get_planet_name(C.int(ipl), (*C.char)(unsafe.Pointer(&goseScratch.spname[0])))
	s := cCharToString(ret)
	goseMutex.Unlock()
	return s
}

// HouseNameStr returns the name of a house system as a Go string (pure Go, 0 allocs).
func HouseNameStr(hsys int32) string {
	h := hsys
	if h != 'i' && h >= 'a' && h <= 'z' {
		h -= 'a' - 'A'
	}
	switch h {
	case 'A', 'E':
		return "equal"
	case 'B':
		return "Alcabitius"
	case 'C':
		return "Campanus"
	case 'D':
		return "equal (MC)"
	case 'F':
		return "Carter poli-equ."
	case 'G':
		return "Gauquelin sectors"
	case 'H':
		return "horizon/azimut"
	case 'I':
		return "Sunshine"
	case 'i':
		return "Sunshine/alt."
	case 'J':
		return "Savard-A"
	case 'K':
		return "Koch"
	case 'L':
		return "Pullen SD"
	case 'M':
		return "Morinus"
	case 'N':
		return "equal/1=Aries"
	case 'O':
		return "Porphyry"
	case 'Q':
		return "Pullen SR"
	case 'R':
		return "Regiomontanus"
	case 'S':
		return "Sripati"
	case 'T':
		return "Polich/Page"
	case 'U':
		return "Krusinski-Pisa-Goelzer"
	case 'V':
		return "equal/Vehlow"
	case 'W':
		return "equal/ whole sign"
	case 'X':
		return "axial rotation system/Meridian houses"
	case 'Y':
		return "APC houses"
	default:
		return "Placidus"
	}
}

// JuldayTime converts a standard Go time.Time to Julian Day (UT).
func JuldayTime(t time.Time, gregflag int32) float64 {
	ut := t.UTC()
	hour := float64(ut.Hour()) + float64(ut.Minute())/60.0 + float64(ut.Second())/3600.0 + float64(ut.Nanosecond())/3.6e12
	return Julday(ut.Year(), int(ut.Month()), ut.Day(), hour, gregflag)
}

// RevjulTime converts a Julian Day (UT) to a standard Go time.Time in UTC.
func RevjulTime(jd float64, gregflag int) time.Time {
	if !isFinite(jd) {
		return time.Time{}
	}
	y, m, d, ut := revjulCore(jd, gregflag)
	totalNsec := int64(math.Round(ut * 3.6e12))
	hour := int(totalNsec / 3_600_000_000_000)
	rem := totalNsec % 3_600_000_000_000
	min := int(rem / 60_000_000_000)
	rem %= 60_000_000_000
	sec := int(rem / 1_000_000_000)
	nsec := int(rem % 1_000_000_000)
	return time.Date(y, time.Month(m), d, hour, min, sec, nsec, time.UTC)
}

// CalcUtSimple provides an ergonomic wrapper around CalcUt, returning a structured Coordinates object.
func CalcUtSimple(tjdUt float64, ipl int, iflag int) (pos Coordinates, iflgret int32, err error) {
	if !isFinite(tjdUt) {
		return Coordinates{}, Err, errors.New(errNonFiniteInput)
	}
	goseMutex.Lock()
	syncTLS()
	goseScratch.serr[0] = 0
	pxx := (*C.double)(unsafe.Pointer(&goseScratch.out1[0]))
	pserr := (*C.char)(unsafe.Pointer(&goseScratch.serr[0]))
	ret := C.swe_calc_ut(C.double(tjdUt), C.int32(ipl), C.int32(iflag), pxx, pserr)
	iflgret = int32(ret)
	if iflgret < 0 {
		errMsg := cBytesToString(goseScratch.serr[:])
		goseMutex.Unlock()
		if errMsg == "" {
			errMsg = "planetary calculation failed"
		}
		return Coordinates{}, iflgret, errors.New(errMsg)
	}
	pos = Coordinates{
		Longitude: goseScratch.out1[0],
		Latitude:  goseScratch.out1[1],
		Distance:  goseScratch.out1[2],
		SpeedLong: goseScratch.out1[3],
		SpeedLat:  goseScratch.out1[4],
		SpeedDist: goseScratch.out1[5],
	}
	goseMutex.Unlock()
	return pos, iflgret, nil
}

// HousesSimple provides an ergonomic wrapper around HousesEx2, returning a structured HousesResult.
func HousesSimple(tjdUt float64, iflag int, geolat, geolon float64, hsys int) (res HousesResult, iflgret int32, err error) {
	if !isFinite(tjdUt) || !isFinite(geolat) || !isFinite(geolon) {
		return HousesResult{}, Err, errors.New(errNonFiniteInput)
	}
	goseMutex.Lock()
	syncTLS()
	clear(goseScratch.out2[:10])
	goseScratch.serr[0] = 0
	pcusps := (*C.double)(unsafe.Pointer(&goseScratch.out1[0]))
	pascmc := (*C.double)(unsafe.Pointer(&goseScratch.out2[0]))
	pserr := (*C.char)(unsafe.Pointer(&goseScratch.serr[0]))
	ret := C.swe_houses_ex2(C.double(tjdUt), C.int32(iflag), C.double(geolat), C.double(geolon), C.int(hsys), pcusps, pascmc, nil, nil, pserr)
	iflgret = int32(ret)
	if iflgret < 0 {
		errMsg := cBytesToString(goseScratch.serr[:])
		goseMutex.Unlock()
		if errMsg == "" {
			errMsg = "houses calculation failed"
		}
		return HousesResult{}, iflgret, errors.New(errMsg)
	}
	copy(res.Cusps[:], goseScratch.out1[:13])
	res.Ascendant = goseScratch.out2[0]
	res.MC = goseScratch.out2[1]
	res.ARMC = goseScratch.out2[2]
	res.Vertex = goseScratch.out2[3]
	res.Equasc = goseScratch.out2[4]
	res.Coasc1 = goseScratch.out2[5]
	res.Coasc2 = goseScratch.out2[6]
	res.Polasc = goseScratch.out2[7]
	goseMutex.Unlock()
	return res, iflgret, nil
}
