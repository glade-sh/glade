# List setting exceptions and component tabs

The named probe ran against Salesforce at every source API from 50.0 through 68.0. An absent list setting raised a null pointer exception at the dereference on line 62. The native log encoded the pipe separators in the debug payload as `&#124;`. The saved Apex test and Glade’s log formatter returned the same wire payload, including both encoded separators and line 62. The historical Apex-test collector copied raw VM debug messages into its JSON outcome. That collection step retained literal pipes. The fold25 comparator at ec74ff52b applies the native pipe encoding to those messages before comparison.

The same scratch org returned zero component tabs by default. After an explicit grant for the application and all five tabs it returned five. Application-only and tab-only grants each returned zero. With the application and one tab it returned one. The five inventories explain the zero and five previously captured for the same deployed components. The effective permissions of the historical users were not recorded.

The baseline Glade observations and the previously located native grid rows are in `baseline.tsv`. The current observations and capture details are in `internal/apextest/testdata/conformance/g3fix_058_identity/org.tsv` and `internal/apextest/testdata/conformance/g3fix_058_controls/org.tsv`.
