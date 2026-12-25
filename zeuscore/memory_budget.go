package zeuscore

const MiB uint64=1<<20

type StorageState struct {
 Known bool
 FreeBytes uint64
 KnowledgeBytes uint64
 PreferredBytes uint64
}

type StorageDecision struct {
 TargetBytes uint64
 AllowGrowth bool
 CompactRecommended bool
}

// KnowledgeStoragePolicy is advisory: it never blocks answering.
// Unknown disk capacity prevents new growth, not retrieval.
func KnowledgeStoragePolicy(s StorageState) StorageDecision {
 target:=s.PreferredBytes
 if target==0{target=50*MiB}
 d:=StorageDecision{TargetBytes:target,CompactRecommended:s.KnowledgeBytes>=target}
 if !s.Known||s.FreeBytes<256*MiB{return d}
 // Preserve free space; grow the soft target only when capacity permits.
 extra:=s.FreeBytes/100
 if extra>target{extra=target}
 if s.KnowledgeBytes>=target&&extra>0&&s.KnowledgeBytes<=^uint64(0)-extra{
 d.TargetBytes=s.KnowledgeBytes+extra
 }
 d.AllowGrowth=s.KnowledgeBytes<d.TargetBytes
 return d
}
