package zeuscore

// SupportTopic is a typed product fact, not a model-generated action.
type SupportTopic string

type SupportFact struct { PT, EN, ES string }

var supportFacts = map[SupportTopic]SupportFact{
 "defender": {"O ZEUVORYX complementa o Defender e não o substitui. Mantenha o Defender ativo.","ZEUVORYX complements Defender and does not replace it. Keep Defender enabled.","ZEUVORYX complementa Defender y no lo sustituye. Mantenga Defender activo."},
 "protections": {"Mantenha Defender, Firewall e SmartScreen ativos. Não recomendamos desativação ou exclusões.","Keep Defender, Firewall and SmartScreen enabled. Do not disable them or add exclusions.","Mantenga Defender, Firewall y SmartScreen activos. No los desactive ni agregue exclusiones."},
 "quarantine": {"A quarentena exige confirmação humana.","Quarantine requires human confirmation.","La cuarentena requiere confirmación humana."},
 "completion": {"Uma varredura cancelada ou parcial não equivale a uma varredura concluída.","A cancelled or partial scan is not a completed scan.","Un análisis cancelado o parcial no equivale a un análisis completo."},
 "telemetry": {"Sem evidência local verificada, não é possível confirmar ausência de ameaças.","Without verified local evidence, absence of threats cannot be confirmed.","Sin evidencia local verificada no se puede confirmar la ausencia de amenazas."},
 "scope": {"A varredura completa tem escopo mais amplo que a rápida, sujeito a limites de acesso e recursos.","A full scan has broader scope than a quick scan, subject to access and resource limits.","El análisis completo tiene un alcance mayor que el rápido, sujeto a límites de acceso y recursos."},
 "receipts": {"As evidências do ZEUVORYX, Defender e ClamAV são independentes.","ZEUVORYX, Defender and ClamAV evidence is independent.","Las evidencias de ZEUVORYX, Defender y ClamAV son independientes."},
 "eco": {"O perfil ECO planejado não utiliza modelo de linguagem; a voz depende de recursos locais compatíveis.","The planned ECO profile does not use a language model; voice depends on compatible local resources.","El perfil ECO previsto no utiliza un modelo de lenguaje; la voz depende de recursos locales compatibles."},
}

// SupportAnswer returns only curated facts. Unknown topics fail closed.
// A caller must establish the topic before using this function.
func SupportAnswer(topic SupportTopic, language string) (string,bool) {
 fact,ok:=supportFacts[topic]
 if !ok {return "",false}
 switch language {
 case "pt": return fact.PT,true
 case "en": return fact.EN,true
 case "es": return fact.ES,true
 default: return "",false
 }
}
