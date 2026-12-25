package zeuscore

import "testing"

func TestKnowledgeStoragePolicy(t *testing.T){
 cases:=[]struct{name string; state StorageState; growth,compact bool}{
 {"unknown",StorageState{},false,false},
 {"normal",StorageState{Known:true,FreeBytes:1024*MiB,KnowledgeBytes:10*MiB},true,false},
 {"expand",StorageState{Known:true,FreeBytes:1024*MiB,KnowledgeBytes:50*MiB},true,true},
 {"pressure",StorageState{Known:true,FreeBytes:100*MiB,KnowledgeBytes:50*MiB},false,true},
 {"large",StorageState{Known:true,FreeBytes:10240*MiB,KnowledgeBytes:1000*MiB},true,true},
 {"overflow",StorageState{Known:true,FreeBytes:10240*MiB,KnowledgeBytes:^uint64(0)},false,true},
 }
 for _,c:=range cases{t.Run(c.name,func(t *testing.T){
 d:=KnowledgeStoragePolicy(c.state)
 if d.AllowGrowth!=c.growth||d.CompactRecommended!=c.compact{t.Fatalf("decision %+v",d)}
 if d.AllowGrowth&&d.TargetBytes<=c.state.KnowledgeBytes{t.Fatal("invalid growth target")}
 })}
}
