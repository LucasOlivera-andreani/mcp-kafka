package catalog

// Defaults devuelve los clusters de la compañía embebidos en el binario.
// Los hosts de qa y prod no están verificados (DISC-01): corregibles con update_cluster.
func Defaults() []Cluster {
	return []Cluster{
		{
			Name:              "test",
			BootstrapServers:  "SSL://cluster-kafka-bootstrap-amq-streams-test.apps.ocptest.andreani.com.ar:443",
			SchemaRegistryURL: "http://apicurioregistry.apps.ocptest.andreani.com.ar/apis/ccompat/v6",
			Origin:            OriginDefault,
			Verified:          true,
		},
		{
			Name:              "qa",
			BootstrapServers:  "SSL://cluster-kafka-bootstrap-amq-streams-qa.apps.ocpqa.andreani.com.ar:443",
			SchemaRegistryURL: "https://apicurioregistry.apps.ocpqa.andreani.com.ar/apis/ccompat/v7",
			Origin:            OriginDefault,
		},
		{
			Name:              "prod-aks",
			BootstrapServers:  "SSL://cluster-kafka-bootstrap-amq-streams-prod.apps.andreani.com.ar:443",
			SchemaRegistryURL: "http://apicurioregistry.apps.ocpprod.andreani.com.ar/apis/ccompat/v7",
			Origin:            OriginDefault,
		},
		{
			Name:              "prod-cce",
			BootstrapServers:  "SSL://cluster-kafka-bootstrap-amq-streams-prod.apps.ocpprod.andreani.com.ar:443",
			SchemaRegistryURL: "http://apicurioregistry.apps.ocpprod.andreani.com.ar/apis/ccompat/v7",
			Origin:            OriginDefault,
		},
	}
}
