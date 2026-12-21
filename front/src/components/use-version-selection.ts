import { computed, ref } from 'vue';

import { PackageService } from '@/api/modules/pkg';
import { PACKAGE_GENERATION } from '@/common/const';

export interface VersionSelectionTarget {
  os?: string;
  os_type?: string;
  cpu_arch?: string;
  version?: string;
}

interface VersionSelectionOptions {
  data: VersionSelectionTarget[];
  batch: boolean;
  releaseType: string;
  isCrossPageSelection: boolean;
  pluginPkgName: string;
}

type SelectableVersion = TargetVersion & {
  as_default: boolean;
  enabled: boolean;
  change_log_zh?: string;
  change_log_en?: string;
};

interface OsVersions {
  name: string;
  versions: SelectableVersion[];
  selected: boolean;
  selectedVersion?: SelectableVersion;
}

// Each dialog instance owns its selection session; callers receive only confirmed targets.
export default function useVersionSelection(options: VersionSelectionOptions) {
  const osVersions = ref<OsVersions[]>();
  const selectedOs = ref<OsVersions>();
  const selectedVersion = ref<SelectableVersion>();

  const loadVersions = async () => {
    let res;
    if (options.releaseType === 'agent') {
      res = await PackageService.ListReleaseAgentBrief({
        page: { limit: 500, offset: 0 },
        generation: PACKAGE_GENERATION,
        exact_include_conditions: {
          release_type: [options.releaseType],
          enabled: [true],
        },
      }).catch(() => ({ total: 0, items: [] }));
    } else if (options.releaseType === 'plugin') {
      res = await PackageService.ListReleasePluginBrief({
        page: { limit: 500, offset: 0 },
        generation: PACKAGE_GENERATION,
        exact_include_conditions: {
          enabled: [true],
          is_hidden: [false],
          ...(options.pluginPkgName ? { name: [options.pluginPkgName] } : {}),
        },
      }).catch(() => ({ total: 0, items: [] }));
    } else {
      res = await PackageService.ListReleaseProxyBrief({
        page: { limit: 500, offset: 0 },
        generation: PACKAGE_GENERATION,
        exact_include_conditions: {
          release_type: [options.releaseType],
          enabled: [true],
        },
      }).catch(() => ({ total: 0, items: [] }));
    }

    const osMap: Record<string, OsVersions> = {};
    // Match exact os_arch keys so prefix pairs like aix_ppc and aix_ppc64 do not collide.
    const filterOsSet = new Set(options.data.map(item => item.os || `${item.os_type}_${item.cpu_arch}`));
    res.items
      .filter(item => options.isCrossPageSelection || filterOsSet.has(`${item.os_type}_${item.cpu_arch}`))
      .forEach((item) => {
        const key = `${item.os_type}_${item.cpu_arch}`;
        if (!osMap[key]) {
          osMap[key] = { name: key, selected: false, versions: [] };
        }
        osMap[key].versions.push(item);
        if (item.as_default) {
          osMap[key].selectedVersion = item;
        }
      });
    osVersions.value = Object.values(osMap);
  };

  const initialize = async () => {
    await loadVersions();
    const target = options.data[0];
    if (target?.os && !options.batch) {
      selectedOs.value = osVersions.value?.find(item => item.name === target.os);
    } else {
      selectedOs.value = osVersions.value?.[0];
    }
    if (target?.version && !options.batch) {
      selectedVersion.value = selectedOs.value?.versions.find(item => item.version === target.version);
    } else {
      selectedVersion.value = selectedOs.value?.versions.find(item => item.as_default)
        || selectedOs.value?.versions[0];
    }
    if (selectedOs.value) {
      selectedOs.value.selected = true;
      selectedOs.value.selectedVersion = selectedVersion.value;
    }
  };

  const selectOs = (os: OsVersions) => {
    if (!options.batch) return;
    osVersions.value?.forEach((item) => {
      item.selected = false;
    });
    os.selected = true;
    selectedOs.value = os;
    selectedVersion.value = os.selectedVersion || os.versions[0];
  };

  const selectVersion = (version: string) => {
    selectedVersion.value = selectedOs.value?.versions.find(item => item.version === version);
    const os = osVersions.value?.find(item => item.name === selectedOs.value?.name);
    if (os) os.selectedVersion = selectedVersion.value;
  };

  const getSelectedVersions = (): TargetVersion[] | undefined => osVersions.value?.flatMap(item => (
    item.selectedVersion ? [{
      version: item.selectedVersion.version,
      os_type: item.selectedVersion.os_type,
      cpu_arch: item.selectedVersion.cpu_arch,
    }] : []
  ));

  return {
    osVersions: computed(() => osVersions.value),
    selectedOs: computed(() => selectedOs.value),
    selectedVersion: computed(() => selectedVersion.value),
    initialize,
    selectOs,
    selectVersion,
    getSelectedVersions,
  };
}
