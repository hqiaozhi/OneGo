import { defineStore } from "pinia";

export interface ClusterInfo {
  id: number;
  name: string;
  server?: string;
  status?: string;
}

export interface NamespaceInfo {
  name: string;
}

export const useClusterStore = defineStore("cluster", {
  state: () => ({
    currentClusterId: localStorage.getItem("current_cluster_id") || "",
    currentClusterName: localStorage.getItem("current_cluster_name") || "",
    currentNamespace: localStorage.getItem("current_namespace") || "all",
    clusterList: [] as ClusterInfo[],
    namespaceList: [] as NamespaceInfo[],
  }),
  getters: {
    isClusterSelected: (state) => !!state.currentClusterId,
    isNamespaceSelected: (state) => !!state.currentNamespace,
    isAllClustersMode: (state) => state.currentClusterId === "all",
    namespaceOptions: (state) => {
      const options: NamespaceInfo[] = [{ name: "all" }];
      for (const ns of state.namespaceList) {
        if (ns.name !== "all") {
          options.push(ns);
        }
      }
      return options;
    },
  },
  actions: {
    setCurrentCluster(cluster: ClusterInfo | { id: "all"; name: string }) {
      const isSameCluster = this.currentClusterId === String(cluster.id);
      this.currentClusterId = String(cluster.id);
      this.currentClusterName = cluster.name;
      localStorage.setItem("current_cluster_id", String(cluster.id));
      localStorage.setItem("current_cluster_name", cluster.name);
      if (!isSameCluster) {
        this.currentNamespace = "all";
        localStorage.setItem("current_namespace", "all");
      }
    },
    setCurrentNamespace(namespace: string) {
      this.currentNamespace = namespace;
      if (namespace) {
        localStorage.setItem("current_namespace", namespace);
      } else {
        localStorage.removeItem("current_namespace");
      }
    },
    setClusterList(clusters: ClusterInfo[]) {
      this.clusterList = clusters;
      if (clusters.length > 0 && !this.currentClusterId) {
        const firstCluster = clusters[0];
        if (firstCluster) {
          this.setCurrentCluster(firstCluster);
        }
      }
    },
    setNamespaceList(namespaces: NamespaceInfo[]) {
      this.namespaceList = namespaces;
    },
    clearNamespace() {
      this.currentNamespace = "";
      localStorage.removeItem("current_namespace");
    },
  },
});
