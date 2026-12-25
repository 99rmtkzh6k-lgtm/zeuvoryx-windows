package signatureav

import ("maps"; "slices")

func cloneValue[T any](p *T) *T {
 if p==nil{return nil}
 v:=*p
 return &v
}

// CloneActivity isolates the optional process measurements.
func CloneActivity(a *Activity) *Activity {
 if a==nil{return nil}
 v:=*a
 v.WorkingSetBytes=cloneValue(a.WorkingSetBytes)
 v.PeakWorkingBytes=cloneValue(a.PeakWorkingBytes)
 return &v
}

// CloneReports preserves nil and isolates mutable report data at publication.
func CloneReports(src []Report) []Report {
 dst:=slices.Clone(src)
 for i:=range dst {
  r:=&dst[i]
  r.Roots=slices.Clone(r.Roots)
  r.UnavailableRoots=slices.Clone(r.UnavailableRoots)
  r.Findings=slices.Clone(r.Findings)
  r.Activity=CloneActivity(r.Activity)
  r.DataScannedMiB=cloneValue(r.DataScannedMiB)
  r.DataReadMiB=cloneValue(r.DataReadMiB)
  r.NativeDurationSeconds=cloneValue(r.NativeDurationSeconds)
  r.LimitNoticeReasons=maps.Clone(r.LimitNoticeReasons)
  r.ErrorMessagesByCategory=maps.Clone(r.ErrorMessagesByCategory)
  r.Evidence.Scanned=cloneValue(r.Evidence.Scanned)
  r.Evidence.EngineInfected=cloneValue(r.Evidence.EngineInfected)
  r.Evidence.KnownSignatures=cloneValue(r.Evidence.KnownSignatures)
  r.Evidence.EngineErrors=cloneValue(r.Evidence.EngineErrors)
 }
 return dst
}
