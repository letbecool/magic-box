package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
)

func main() {
	//var uncompressed_data = []bool{true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true}
	
	analysis()

	//	Compression(uncompressed_data)

}

func analysis() {

	dataGeneration()

}

//writes generated data
func writeDatainputtofile(plane_height int, data_node_loation int, length_of_data int) {

	file, err := os.OpenFile("inputrecords.csv", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
	defer file.Close()
	if err != nil {
		log.Fatalln("failed to open file", err)
	}

	w := csv.NewWriter(file)
	defer w.Flush()

	row := []string{strconv.Itoa(plane_height), strconv.Itoa(data_node_loation), strconv.Itoa(length_of_data)}
	if err := w.Write(row); err != nil {
		log.Fatalln("error writing record to file", err)
	}

}

//writes output from engine
func writeDataoutputtofileForTreeTraversal(plane_height int, data_node_loation int, length_of_data int) {

	file, err := os.OpenFile("writeDataoutputtofileForTreeTraversal.csv", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
	defer file.Close()
	if err != nil {
		log.Fatalln("failed to open file", err)
	}

	w := csv.NewWriter(file)
	defer w.Flush()

	row := []string{strconv.Itoa(plane_height), strconv.Itoa(data_node_loation), strconv.Itoa(length_of_data)}
	if err := w.Write(row); err != nil {
		log.Fatalln("error writing record to file", err)
	}

}

//writes output from engine
func writeDataoutputtofileForSegmentation(plane_height int, data_node_loation int, flyvalue int, segment_location int, node_binary, fly_binary string, binary_plane_height string, binary_segment_location string, lengthofuncompresseddata int, totallengthoffly int, totallengthof_newfly int) {

	file, err := os.OpenFile("writeDataoutputtofileForSegmentation.csv", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
	defer file.Close()
	if err != nil {
		log.Fatalln("failed to open file", err)
	}

	w := csv.NewWriter(file)
	defer w.Flush()
	row := []string{strconv.Itoa(plane_height), strconv.Itoa(data_node_loation), strconv.Itoa(flyvalue), strconv.Itoa(segment_location), node_binary, fly_binary, binary_plane_height, binary_segment_location, strconv.Itoa(lengthofuncompresseddata), strconv.Itoa(totallengthoffly), strconv.Itoa(totallengthof_newfly)}
	if err := w.Write(row); err != nil {
		log.Fatalln("error writing record to file", err)
	}

}

//write output of reconstruction of data

func writeDataoutputtoReconstructionfile(new_node_location int, plane_height int, constructed_single_bit bool, sizeofreconstructed_data int) {

	file, err := os.OpenFile("writeDataoutputtoReconstructionfile.csv", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
	defer file.Close()
	if err != nil {
		log.Fatalln("failed to open file", err)
	}

	w := csv.NewWriter(file)
	defer w.Flush()

	row := []string{strconv.Itoa(new_node_location), strconv.Itoa(plane_height), strconv.FormatBool(constructed_single_bit), strconv.Itoa(sizeofreconstructed_data)}
	if err := w.Write(row); err != nil {
		log.Fatalln("error writing record to file", err)
	}

}

//writes output from engine
func basefly(old_flyvalue int, new_fly_value string, new_base_value int) {

	file, err := os.OpenFile("basefly.csv", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
	defer file.Close()
	if err != nil {
		log.Fatalln("failed to open file", err)
	}

	w := csv.NewWriter(file)
	defer w.Flush()

	row := []string{strconv.Itoa(old_flyvalue), new_fly_value, strconv.Itoa(new_base_value)}
	if err := w.Write(row); err != nil {
		log.Fatalln("error writing record to file", err)
	}

}

func dataGeneration() {
	for datalength := 8; datalength < 9; datalength++ {
		j := 0
		var uncompressed_data []bool
		number_of_locations := int(math.Pow(2, float64(datalength)))

		for data := 0; data < number_of_locations; data++ {

			//decimal to binary conversion
			binary_of_data := strconv.FormatInt(int64(data), 2)
			// converting string of bool to  array of bool
			binary := stringtoBoolconversion(binary_of_data)

			if len(binary) < datalength {
				for i := 0; i < datalength-len(binary); i++ {
					uncompressed_data = append(uncompressed_data, false)

				}
			}

			uncompressed_data = append(uncompressed_data, binary...)
			//writeDatainputtofile(datalength-1, data, len(uncompressed_data))
			Compression(uncompressed_data)

			j++
			uncompressed_data = nil

			//check length of binary is equivalent to plane height

			//if length is less then add 0's on left

			//convert binary to boolean

		}

	}

}

func stringtoBoolconversion(stringdata string) (binary []bool) {
	i := 0
	var binaryvalue bool

	var uncompressed_data = []bool{}
	for _, value := range stringdata {

		if string(value) == "0" {
			binaryvalue = false

		} else if string(value) == "1" {
			binaryvalue = true
		}

		uncompressed_data = append(uncompressed_data, binaryvalue)
		i++
	}
	return uncompressed_data
}

func Compression(uncompressed_data []bool) {

	constructed_single_bit := constructionEntry(uncompressed_data)

	//constructing location
	node_location, plane_height := treeEntry(constructed_single_bit, uncompressed_data)

	//writing on file for Analysis purpose, original length of uncompressed data is located in (plane_height, node_location) for compression
	//writeDataoutputtofileForTreeTraversal(plane_height, node_location, len(uncompressed_data))

	//segmentation
	flyvalue, segment_location := segmentation(node_location, plane_height)

	fmt.Println("fly value received", flyvalue)

	//optimizing base values
	new_fly_value := plane(flyvalue)

	new_base_value := inversePlane(new_fly_value)

	//conversion to binary of obtained number
	toBinary(int64(node_location), int64(flyvalue), int64(plane_height), int64(segment_location), len(uncompressed_data), new_fly_value)

	basefly(flyvalue, new_fly_value, new_base_value)

	fmt.Println("old fly value : ", flyvalue, "new fly  value :", new_fly_value, "new base value :", new_base_value)
	//below is for adding plane for actual fly value which is sent for motion
	// obtained current fly value is taken as base value and finding new fly value using plane function.
	
	//flyvalue, plane_height, segment_location = inversePlane(flyvalue_T)

	//As data is received again sent for reconstruction for utilization of data


	//re segmenation
	new_node_location := reSegmentation(flyvalue, plane_height, segment_location)

	//reconstruction of data
	reconstructed_data := setStartCordinate(new_node_location, plane_height, constructed_single_bit)

	if len(reconstructed_data) == 0 {
		fmt.Println("zero length")
	}

	//writeDataoutputtoReconstructionfile(new_node_location, plane_height, constructed_single_bit, len(reconstructed_data))

}

/*
Below is for Two bit formulation
*/
//instead of boolean, here integer of 0 and 1 is used.
//convert into bool when ever it is required.
func twobitformulation_int(x int, y int) int {
	keyvalue := [2][2]int{{0, 1}, {0, 1}}
	return (keyvalue[x][y])
}

//directly boolean is passed and retured as boolean for compression formulation
func twobitformulation_bool(x bool, y bool) bool {
	var index1 int
	var index2 int
	if x {
		index1 = 1
	} else {
		index1 = 0
	}
	if y {
		index2 = 1
	} else {
		index2 = 0
	}
	keyvalue := [2][2]bool{{false, true}, {false, true}}
	return (keyvalue[index1][index2])
}

/*
below is for single bit construction from original uncompressed data.
*/

func constructionEntry(dummy_decompressed_data []bool) bool {
	return construction(dummy_decompressed_data)
}

func construction(decompressed_data []bool) bool {
	// pick last element of an array
	return decompressed_data[len(decompressed_data)-1]
}

/*
Below is for data reconsrtuction tree generation
*/
//Choosing a tree
//@wdr holds the binary value to choose Either tree-0 or tree-1 based on Wold data representer after construction
func treeEntry(wdr bool, uncompressed_data []bool) (int, int) {

	if wdr {
		return treeOne(uncompressed_data)
	} else {
		return treeZero(uncompressed_data)
	}

}

type tree struct {
	plane_height          int
	parent_node_location  int
	current_node_location int
	child_node_location   int
}

func treeZero(decompressed_data []bool) (int, int) {
	t := &tree{}
	t.current_node_location = 0
	t.child_node_location = 0

	//fetching  original data only in  array
	// h= 1
	//starting from plane height 1
	//pick current node location to get next child location using second, third, .... upto all data in array
	//i is current where parent reside plane heigh
	//climbing down with the ladder using the 2 times current location or additional one
	// respectively for
	// 0 and 1 selected from the arrary as a next ladder end point as a heuristics.
	for i := 2; i <= len(decompressed_data); i++ {
		t.child_node_location = downLadder(t.current_node_location, decompressed_data[len(decompressed_data)-i])

		t.current_node_location = t.child_node_location
	}
	t.plane_height = len(decompressed_data) - 1

	return t.child_node_location, len(decompressed_data) - 1

}
func treeOne(decompressed_data []bool) (int, int) {
	t := &tree{}
	t.current_node_location = 0
	t.child_node_location = 0

	//fetching  original data only in  array

	//starting from plane height 0 to jump h = 1
	//pick current node location to get next child location using second, third, .... upto all data in array
	// at the begaining  we picked last bit we pushed in the array and set the default values for tree to rembember
	// the what value left  in priviious node.
	// so we are at plane height 0 and wants to jump to next plane height 1 by using tree and continue to climb through
	// ladder using downLadder().
	// ToDo : change/fix the ladder convention.
	//is current where parent reside plane height
	for i := 2; i <= len(decompressed_data); i++ {
		t.child_node_location = downLadder(t.current_node_location, decompressed_data[len(decompressed_data)-i])
		
		t.current_node_location = t.child_node_location
	}
	t.plane_height = len(decompressed_data) - 1
	return t.child_node_location, len(decompressed_data) - 1
}

/*
Following deals with retriving data from given cordinate
*/
// to retrieve it requires tree to choose either three-1 or tree-0
// single bit representer is required to choose the tree
// node location is required choose the leaf of the tree to start to pickup the bits which are set in the path of the tree on each node
// let the cordinate of the node to start to pick up data is (plane height, node location)

func setStartCordinate(node_location int, plane_height int, single_bit_representer bool) []bool {
	//plane height is used to determine the arrary lenght to retrieve all element using up ladder

	if single_bit_representer {
		return treeOneToRetrieve(node_location, plane_height)
	} else {
		return treeZeroToRetrieve(node_location, plane_height)
	}

}

/*
Following deals with ladder position
*/
//upLadder climbs up to the tree in decompression phase to find parent node location
func upLadder(child int, heuristics bool) int {
	if heuristics {
		return ((child - 1) / 2)
	} else {
		return (child / 2)
	}
}

//downLadder Climbs down the tree in appropraite node location and return child node location in compression phase
func downLadder(parent int, heuristics bool) int {
	if heuristics {
		return ((2 * parent) + 1)
	} else {
		return (2 * parent)
	}
}

func initialheuristicsFinder(current_node_location int) bool {

	if current_node_location%2 == 0 {
		return false
	} else {
		return true
	}
}

func treeZeroToRetrieve(node_location int, plane_height int) []bool {

	t := tree{}
	t.current_node_location = node_location
	//setting initial value as zero for initialization of variable
	t.parent_node_location = 0
	//here same array variable is used as decompressed_data[]
	decompressed_data := []bool{}

	for i := 0; i < plane_height; i++ {
		decompressed_data = append(decompressed_data, initialheuristicsFinder(t.current_node_location))
		t.parent_node_location = upLadder(t.current_node_location, initialheuristicsFinder(t.current_node_location))
		t.current_node_location = t.parent_node_location
	}
	//adding single bit representer
	decompressed_data = append(decompressed_data, false)
	return decompressed_data
}

func treeOneToRetrieve(node_location int, plane_height int) []bool {
	t := tree{}
	t.current_node_location = node_location
	//setting initial value as zero for initialization of variable
	t.parent_node_location = 0
	//here same array variable is used as decompressed_data[]
	decompressed_data := []bool{}

	for i := 0; i < plane_height; i++ {

		decompressed_data = append(decompressed_data, initialheuristicsFinder(t.current_node_location))
		t.parent_node_location = upLadder(t.current_node_location, initialheuristicsFinder(t.current_node_location))
		t.current_node_location = t.parent_node_location
	}
	//adding single bit representer
	decompressed_data = append(decompressed_data, true)
	return decompressed_data
}

// following segmentation is for construction phase
func segmentation(node_location int, plane_height int) (int, int) {

	//for node location segmentation
	beta1, beta2, beta3 := threeSegment(plane_height)
	flyvalue, segment_location := mappingSegment(node_location, beta1, beta2, beta3)

	return flyvalue, segment_location
}

func threeSegment(plane_height int) (beta1 int, beta2 int, beta3 int) {

	// number_of_segment := 3

	alpha := int(math.Pow(2, float64(plane_height)))
	//taking floor value
	beta2 = alpha / 3
	beta3 = beta2
	beta1 = alpha - beta2 - beta3
	return beta1, beta2, beta3
}

//location x is mapped with the segment
func mappingSegment(x int, beta1 int, beta2 int, beta3 int) (flyvalue int, segment_location int) {

	locationmapper_beta1 := beta1
	locationmapper_beta2 := beta1 + beta2
	locationmapper_beta3 := beta1 + beta2 + beta3

	if x >= locationmapper_beta2 && x < locationmapper_beta3 {

		flyvalue := x - locationmapper_beta2
		return flyvalue, int(2)
	} else if x >= locationmapper_beta1 && x < locationmapper_beta2 {

		flyvalue := x - locationmapper_beta1
		return flyvalue, int(1)
	} else if x >= 0 && x < locationmapper_beta1 {

		flyvalue := x
		return flyvalue, int(0)
	} else {
		fmt.Println("\n *** \n Out of range occured, below results are just for debugging purpose \n *** \n ")

	}
	return flyvalue, int(0)
}

//following resegmentation is for reconstruction phase
func reSegmentation(fly_value int, plane_height int, segment_location int) (node_location int) {

	//for node location
	beta1, beta2, beta3 := threeSegment(plane_height)
	node_location = remappingSegment(segment_location, fly_value, beta1, beta2, beta3)

	return node_location
}

//location x is mapped with the segment for relocaton
func remappingSegment(segment_location int, x int, beta1 int, beta2 int, beta3 int) (node_location int) {

	locationmapper_beta1 := beta1
	locationmapper_beta2 := beta1 + beta2
	//locationmapper_beta3 := beta1 + beta2 + beta3
	

	if segment_location == int(0) {
		return x
	} else if segment_location == int(1) {
		node_location := x + locationmapper_beta1
		return node_location
	} else if segment_location == int(2) {
		node_location := x + locationmapper_beta2
		return node_location
	} else {
		fmt.Println("\n *** \n Out of range occured on resegmentation, below results are just for debugging purpose  ")
		fmt.Println("node location \t ", node_location, " \n fly value", x, "\n Segment Location \t ", segment_location, "\n *** \n ")

	}
	return node_location
}

//Binary conversion
func toBinary(node_location int64, flyvalue int64, plane_height int64, segment_location int64, lengthofuncompresseddata int, new_fly_value string) {

	node_binary := strconv.FormatInt(node_location, 2)

	fly_binary := strconv.FormatInt(flyvalue, 2)

	binary_plane_height := strconv.FormatInt(plane_height, 2)

	binary_segment_location := strconv.FormatInt(segment_location, 2)
	
	//node_binary, fly_binary, binary_plane_height, binary_segment_location

	totallengthoffly := len(fly_binary + binary_segment_location)

	totallengthof_newfly := len(new_fly_value + binary_segment_location)

	writeDataoutputtofileForSegmentation(int(plane_height), int(node_location), int(flyvalue), int(segment_location), node_binary, fly_binary, binary_plane_height, binary_segment_location, lengthofuncompresseddata, totallengthoffly, totallengthof_newfly)
}

//plane functions

func plane(flyvalue int) string {

	new_fly_value := frombaseTofetchFlyvalue(flyvalue)
	fmt.Println(new_fly_value)
	return new_fly_value
}

func inversePlane(flyvalue string) (basevalue int) {

	basevalue = fromflyTofetchBasevalue(flyvalue)
	fmt.Println(basevalue)

	return basevalue

}

func frombaseTofetchFlyvalue(flyvalue int) (newflyvalue string) {
	table_fly := make(map[int]string)
	temp := make(map[int]string)

	table_fly[0] = "0"
	table_fly[1] = "1"
	table_fly[2] = "00"
	table_fly[3] = "01"
	table_fly[4] = "10"
	table_fly[5] = "11"
	table_fly[6] = "000"
	table_fly[7] = "001"

	table_fly[8] = "010"
	table_fly[9] = "011"
	table_fly[10] = "100"
	table_fly[11] = "101"
	table_fly[12] = "110"
	table_fly[13] = "111"
	table_fly[14] = "0000"
	table_fly[15] = "0001"

	table_fly[16] = "0010"
	table_fly[17] = "0011"
	table_fly[18] = "0100"
	table_fly[19] = "0101"
	table_fly[20] = "0110"
	table_fly[21] = "0111"
	table_fly[22] = "1000"
	table_fly[23] = "1001"
	table_fly[24] = "1010"
	table_fly[25] = "1011"
	table_fly[26] = "1100"
	table_fly[27] = "1101"
	table_fly[28] = "1110"
	table_fly[29] = "1111"
	table_fly[30] = "00000"
	table_fly[31] = "00001"

	
	newflyvalue = table_fly[flyvalue]
	fmt.Println(newflyvalue)
	return newflyvalue

}

func fromflyTofetchBasevalue(newflyvalue string) (basevalue int) {
	table_base := make(map[string]int)

	table_base["0"] = 0
	table_base["1"] = 1
	table_base["00"] = 2
	table_base["01"] = 3
	table_base["10"] = 4
	table_base["11"] = 5
	table_base["000"] = 6
	table_base["001"] = 7

	table_base["010"] = 8
	table_base["011"] = 9
	table_base["100"] = 10
	table_base["101"] = 11
	table_base["110"] = 12
	table_base["111"] = 13
	table_base["0000"] = 14
	table_base["0001"] = 15

	basevalue = table_base[newflyvalue]
	fmt.Println(basevalue)
	return basevalue

}
