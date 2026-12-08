package subscription

// ContentReport summarizes parser outcomes without returning raw input,
// identifiers, endpoints, parameters or credentials. Basic structure is
// not proof of protocol compatibility or operational connectivity.
type ContentReport struct {
 Invalid int `json:"invalid"`
 BasicStructure int `json:"basic_structure"`
 NeedsReview int `json:"needs_review"`
 UnknownProtocol int `json:"unknown_protocol"`
}

// InspectContent reports the existing parser's classifications. A rejected
// document counts as one invalid document, not as one invalid profile;
// the parser does not return partial results after a document error.
func InspectContent(body []byte) ContentReport {
 profiles,err:=Parse(body)
 if err!=nil {return ContentReport{Invalid:1}}
 var report ContentReport
 for _,p:=range profiles {
  switch p.Status {
  case "unvalidated":
   report.BasicStructure++
  case "unknown-protocol":
   report.UnknownProtocol++
  default:
   report.NeedsReview++
  }
 }
 return report
}
