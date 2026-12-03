// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package normalization

import (
	"slices"
	"testing"
)

func TestGetCountryCodeUS(t *testing.T) {
	usNormalizer, _ := newUS()

	countryCode := usNormalizer.GetCountryCode()

	if countryCode != "us" {
		t.Errorf("got %s, want dk", countryCode)
	}
}

func TestPostalCodeUS(t *testing.T) {
	usNormalizer, _ := newUS()

	tests := []struct {
		name   string
		input  string
		expect string
	}{
		{name: "Letters should be removed", input: "AA 12345asdf", expect: "12345"},
		{name: "Letters should be removed", input: "AA 12345 asdf", expect: "12345"},
		{name: "Numbers be should be removed after a dash", input: "acdsvsdv 12345-1234", expect: "12345"},
		{name: "special characters should be removed", input: "acdsvsdv 12345 !@#$%^&*()", expect: "12345"},
		{name: "special non numbers should be removed", input: " ASDF 12345", expect: "12345"},
		{name: "dash before postal code", input: "Zip - 12345", expect: "12345"},
		{name: "zip+4 without dash", input: "123456789", expect: "12345"},
		{name: "zip+4 with space", input: "12345 6789", expect: "12345"},
		{name: "state prefix with dash", input: "CA-90210", expect: "90210"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, err := usNormalizer.PostalCode(test.input)
			if err != nil {
				t.Errorf("got error %v, want nil", err)
			}

			if res != test.expect {
				t.Errorf("got %s, want %s", res, test.expect)
			}
		})
	}
}

func TestCityUS(t *testing.T) {
	usNormalizer, _ := newUS()

	tests := []struct {
		name   string
		input  string
		expect string
	}{
		{name: "Letters should be lower case", input: "Los Angeles", expect: "los angeles"},
		{name: "Whitespaces should be trimmed", input: "   Los Angeles   ", expect: "los angeles"},
		{name: "Special characters should be removed", input: "Los Ang+/(){}[]<>!§'$%&=?*#€¿_\":;ele12345s   ", expect: "los angeles"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, err := usNormalizer.City(test.input)
			if err != nil {
				t.Errorf("got error %v, want nil", err)
			}

			if res != test.expect {
				t.Errorf("got %s, want %s", res, test.expect)
			}
		})
	}
}

func TestStreetUS(t *testing.T) {
	usNormalizer, _ := newUS()

	tests := []struct {
		name   string
		input  string
		expect []string
	}{
		{name: "split at new line", input: "street \n part2", expect: []string{"street", "part"}},
		{name: "split at comma", input: "street , part2", expect: []string{"street", "part"}},
		{name: "replace north", input: "street n", expect: []string{"street north"}},
		{name: "replace south", input: "street s", expect: []string{"street south"}},
		{name: "replace west", input: "street w", expect: []string{"street west"}},
		{name: "replace east", input: "street e", expect: []string{"street east"}},
		{name: "replace northeast", input: "street ne", expect: []string{"street northeast"}},
		{name: "replace southeast", input: "street se", expect: []string{"street southeast"}},
		{name: "replace northwest", input: "street nw", expect: []string{"street northwest"}},
		{name: "replace southwest", input: "street sw", expect: []string{"street southwest"}},
		{name: "not replace e at the end of a word", input: "streete", expect: []string{"streete"}},
		{name: "delete floor and suite", input: "street floor suite", expect: []string{"street"}},
		{name: "replace st", input: "someSt st", expect: []string{"somest street"}},
		{name: "replace dr", input: "someDr dr", expect: []string{"somedr drive"}},
		{name: "replace rd", input: "somerd rd", expect: []string{"somerd road"}},
		{name: "replace rd", input: "someave ave", expect: []string{"someave avenue"}},
		{name: "replace blvd", input: "someblvd blvd", expect: []string{"someblvd boulevard"}},
		{name: "replace hwy", input: "somehwy hwy", expect: []string{"somehwy highway"}},
		{name: "replace pkwy", input: "somepkwy pkwy", expect: []string{"somepkwy parkway"}},
		{name: "replace number - test1", input: "8825 n. 23rd Ave Suite 100", expect: []string{"north 23rd avenue"}},
		{name: "replace number - test2", input: "1660 Whatever Ave", expect: []string{"whatever avenue"}},
		{name: "replace number - test3", input: "8825 n. 23rd Ave Suite 100 22nd rd asdf", expect: []string{"north 23rd avenue 22nd road asdf"}},
		{name: "replace number - test4", input: "477 Broadway 2 nd FL", expect: []string{"broadway"}},
		{name: "saint vs street with unit number", input: "St Charles St Apt 5B", expect: []string{"saint charles street"}},
		{name: "street with unit letter", input: "123 Main St Apt B", expect: []string{"main street"}},
		{name: "street with suite number and letter", input: "123 Main St Suite 100b", expect: []string{"main street"}},
		{name: "unit letter is not a direction", input: "123 Main St Unit E", expect: []string{"main street"}},
		{name: "saint followed by name", input: "Saint Charles Street", expect: []string{"saint charles street"}},
		{name: "expand mt in street", input: "Mt Vernon Ave", expect: []string{"mount vernon avenue"}},
		{name: "expand ft in street", input: "Ft Washington Ave", expect: []string{"fort washington avenue"}},
		{name: "persist ordinal before square", input: "1st Sq", expect: []string{"1st square"}},
		{name: "persist ordinal before way", input: "21st Way", expect: []string{"21st way"}},
		{name: "join spaced ordinal", input: "3 rd Ave", expect: []string{"3rd avenue"}},
		{name: "do not join number with saint", input: "100 St Charles Ave", expect: []string{"saint charles avenue"}},
		{name: "strip spelled house number one", input: "One Main St", expect: []string{"main street"}},
		{name: "strip spelled house number two", input: "Two Main St", expect: []string{"main street"}},
		{name: "strip spelled house number three", input: "Three Main St", expect: []string{"main street"}},
		{name: "strip spelled house number four", input: "Four Main St", expect: []string{"main street"}},
		{name: "strip spelled house number five", input: "Five Main St", expect: []string{"main street"}},
		{name: "strip spelled house number six", input: "Six Main St", expect: []string{"main street"}},
		{name: "strip spelled house number seven", input: "Seven Main St", expect: []string{"main street"}},
		{name: "strip spelled house number eight", input: "Eight Main St", expect: []string{"main street"}},
		{name: "strip spelled house number nine", input: "Nine Main St", expect: []string{"main street"}},
		{name: "strip spelled house number ten", input: "Ten Main St", expect: []string{"main street"}},
		{name: "keep number word inside street name", input: "NE One Microsoft Way", expect: []string{"northeast one microsoft way"}},
		{name: "keep number word as only token", input: "One", expect: []string{"one"}},
		{name: "keep word starting with number word", input: "Oneida St", expect: []string{"oneida street"}},
		{name: "strip spelled house number per line", input: "Suite 100\nOne Dell Way", expect: []string{"dell way"}},
		{name: "strip spelled house number after comma", input: "Building 2, One Dell Way", expect: []string{"dell way"}},
		{name: "do not strip eleven", input: "Eleven Times Square", expect: []string{"eleven times square"}},
		{name: "strip leading the", input: "The American Road", expect: []string{"american road"}},
		{name: "strip leading the after house number", input: "1 The American Road", expect: []string{"american road"}},
		{name: "strip leading the after spelled house number", input: "One The Strand", expect: []string{"strand"}},
		{name: "strip leading the per line", input: "Suite 100, The Embarcadero", expect: []string{"embarcadero"}},
		{name: "keep the in the middle", input: "1095 Avenue of the Americas", expect: []string{"avenue the americas"}},
		{name: "keep the as only token", input: "The", expect: []string{"the"}},
		{name: "keep word starting with the", input: "Theodore Ln", expect: []string{"theodore lane"}},
		{name: "ordinal floor after st", input: "123 Main St 2nd Floor", expect: []string{"main street"}},
		{name: "ordinal fl after st", input: "123 Main St 3rd Fl", expect: []string{"main street"}},
		{name: "spaced ordinal floor", input: "123 Main St 2 nd Floor", expect: []string{"main street"}},
		{name: "ordinal floor as own line", input: "123 Main St, 14th Floor", expect: []string{"main street"}},
		{name: "ordinal street is kept", input: "1 E 42nd St", expect: []string{"east 42nd street"}},
		{name: "queens house number", input: "123-45 Queens Blvd", expect: []string{"queens boulevard"}},
		{name: "queens house number with directional", input: "37-18 Northern Blvd", expect: []string{"northern boulevard"}},
		{name: "unit with dash", input: "123 Main St Unit 2-B", expect: []string{"main street"}},
		{name: "unit with letter dash number", input: "123 Main St Apt B-2", expect: []string{"main street"}},
		{name: "unit with number range", input: "123 Main St Suite 4-12", expect: []string{"main street"}},
		{name: "dash inside name is kept", input: "One Coca-Cola Plaza", expect: []string{"coca-cola plaza"}},
		{name: "standalone dash is removed", input: "123 - Main St", expect: []string{"main street"}},
		{name: "interstate shorthand", input: "10 I-95", expect: []string{"interstate"}},
		{name: "interstate shorthand without dash", input: "10 I95", expect: []string{"interstate"}},
		{name: "interstate written out", input: "100 Interstate 95", expect: []string{"interstate"}},
		{name: "interstate with directional", input: "I-95 N", expect: []string{"interstate north"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, err := usNormalizer.Street(test.input)
			if err != nil {
				t.Errorf("got error %v, want nil", err)
			}

			if !slices.Equal(test.expect, res) {
				t.Errorf("got %v, want %v", res, test.expect)
			}
		})
	}
}

// Test cases based on publicly known headquarters addresses of large US companies.

func TestStreetUSCompanies(t *testing.T) {
	usNormalizer, err := newUS()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		input  string
		expect []string
	}{
		{name: "Apple", input: "One Apple Park Way", expect: []string{"apple park way"}},
		{name: "Microsoft", input: "One Microsoft Way", expect: []string{"microsoft way"}},
		{name: "Microsoft OSM road name", input: "NE One Microsoft Way", expect: []string{"northeast one microsoft way"}},
		{name: "Dell", input: "One Dell Way", expect: []string{"dell way"}},
		{name: "Wendy's", input: "One Dave Thomas Blvd", expect: []string{"dave thomas boulevard"}},
		{name: "Anheuser-Busch", input: "One Busch Place", expect: []string{"busch place"}},
		{name: "Nike", input: "One Bowerman Drive", expect: []string{"bowerman drive"}},
		{name: "Penn Plaza", input: "Two Penn Plaza", expect: []string{"penn plaza"}},
		{name: "Ford", input: "1 American Road", expect: []string{"american road"}},
		{name: "Ford OSM road name", input: "The American Road", expect: []string{"american road"}},
		{name: "Google", input: "1600 Amphitheatre Parkway", expect: []string{"amphitheatre parkway"}},
		{name: "Amazon", input: "410 Terry Ave N", expect: []string{"terry avenue north"}},
		{name: "Meta", input: "1 Hacker Way", expect: []string{"hacker way"}},
		{name: "Walmart", input: "702 SW 8th St", expect: []string{"southwest 8th street"}},
		{name: "Coca-Cola", input: "One Coca-Cola Plaza NW", expect: []string{"coca-cola plaza northwest"}},
		{name: "Starbucks", input: "2401 Utah Ave S", expect: []string{"utah avenue south"}},
		{name: "Intel", input: "2200 Mission College Blvd", expect: []string{"mission college boulevard"}},
		{name: "Salesforce with floor", input: "415 Mission St, 3rd Floor", expect: []string{"mission street"}},
		{name: "Salesforce multiline", input: "Salesforce Tower\n415 Mission St", expect: []string{"salesforce tower", "mission street"}},
		{name: "IBM", input: "1 New Orchard Road", expect: []string{"new orchard road"}},
		{name: "JPMorgan", input: "383 Madison Ave", expect: []string{"madison avenue"}},
		{name: "Goldman Sachs", input: "200 West St", expect: []string{"west street"}},
		{name: "FedEx", input: "942 South Shady Grove Road", expect: []string{"south shady grove road"}},
		{name: "UPS", input: "55 Glenlake Pkwy NE", expect: []string{"glenlake parkway northeast"}},
		{name: "Home Depot", input: "2455 Paces Ferry Rd SE", expect: []string{"paces ferry road southeast"}},
		{name: "McDonald's", input: "110 N Carpenter St", expect: []string{"north carpenter street"}},
		{name: "PepsiCo", input: "700 Anderson Hill Rd", expect: []string{"anderson hill road"}},
		{name: "Procter & Gamble", input: "1 Procter & Gamble Plaza", expect: []string{"procter gamble plaza"}},
		{name: "Johnson & Johnson", input: "1 Johnson & Johnson Plaza", expect: []string{"johnson johnson plaza"}},
		{name: "Pfizer", input: "66 Hudson Blvd E", expect: []string{"hudson boulevard east"}},
		{name: "Disney", input: "500 S Buena Vista St", expect: []string{"south buena vista street"}},
		{name: "Target", input: "1000 Nicollet Mall", expect: []string{"nicollet mall"}},
		{name: "Costco", input: "999 Lake Dr", expect: []string{"lake drive"}},
		{name: "Nvidia", input: "2788 San Tomas Expy", expect: []string{"san tomas expressway"}},
		{name: "Cisco", input: "170 W Tasman Dr", expect: []string{"west tasman drive"}},
		{name: "Verizon", input: "1095 Avenue of the Americas", expect: []string{"avenue the americas"}},
		{name: "AT&T", input: "208 S Akard St", expect: []string{"south akard street"}},
		{name: "Bank of America", input: "100 N Tryon St", expect: []string{"north tryon street"}},
		{name: "3M", input: "3M Center", expect: []string{"center"}},
		{name: "Caterpillar with suite", input: "5205 N O'Connor Blvd, Suite 100", expect: []string{"north oconnor boulevard"}},
		{name: "Uber", input: "1725 3rd St", expect: []string{"3rd street"}},
		{name: "CVS", input: "One CVS Dr", expect: []string{"cvs drive"}},
		{name: "Twitter with suite", input: "1355 Market St, Suite 900", expect: []string{"market street"}},
		{name: "Emerson", input: "8000 W Florissant Ave", expect: []string{"west florissant avenue"}},
		{name: "AutoNation", input: "200 SW 1st Ave", expect: []string{"southwest 1st avenue"}},
		{name: "Danaher with suite", input: "2200 Pennsylvania Ave NW, Suite 800W", expect: []string{"pennsylvania avenue northwest"}},
		{name: "Fannie Mae", input: "1100 15th St NW", expect: []string{"15th street northwest"}},
		{name: "Marathon Petroleum", input: "539 S Main St", expect: []string{"south main street"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, err := usNormalizer.Street(test.input)
			if err != nil {
				t.Errorf("got error %v, want nil", err)
			}

			if !slices.Equal(test.expect, res) {
				t.Errorf("got %q, want %q", res, test.expect)
			}
		})
	}
}

func TestCityUSCompanies(t *testing.T) {
	usNormalizer, err := newUS()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		input  string
		expect string
	}{
		{name: "Apple", input: "Cupertino", expect: "cupertino"},
		{name: "Google", input: "Mountain View", expect: "mountain view"},
		{name: "Anheuser-Busch", input: "St. Louis", expect: "saint louis"},
		{name: "3M", input: "St. Paul", expect: "saint paul"},
		{name: "American Airlines", input: "Fort Worth", expect: "fort worth"},
		{name: "AutoNation", input: "Ft. Lauderdale", expect: "fort lauderdale"},
		{name: "Hanesbrands", input: "Winston-Salem", expect: "winston-salem"},
		{name: "Dell", input: "  Round Rock ", expect: "round rock"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, err := usNormalizer.City(test.input)
			if err != nil {
				t.Errorf("got error %v, want nil", err)
			}

			if res != test.expect {
				t.Errorf("got %q, want %q", res, test.expect)
			}
		})
	}
}

func TestPostalCodeUSCompanies(t *testing.T) {
	usNormalizer, err := newUS()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		input  string
		expect string
	}{
		{name: "Apple", input: "CA 95014", expect: "95014"},
		{name: "Microsoft ZIP+4", input: "WA 98052-6399", expect: "98052"},
		{name: "Johnson & Johnson leading zero", input: "NJ 08933", expect: "08933"},
		{name: "CVS leading zero", input: "RI 02895", expect: "02895"},
		{name: "Anheuser-Busch ZIP+4", input: "MO 63118-1852", expect: "63118"},
		{name: "Danaher with city and state", input: "Washington, DC 20037", expect: "20037"},
		{name: "Tesla", input: "TX 78725", expect: "78725"},
		{name: "Walmart with city ZIP+4", input: "Bentonville, AR 72716-0215", expect: "72716"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, err := usNormalizer.PostalCode(test.input)
			if err != nil {
				t.Errorf("got error %v, want nil", err)
			}

			if res != test.expect {
				t.Errorf("got %q, want %q", res, test.expect)
			}
		})
	}
}
