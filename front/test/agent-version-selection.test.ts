// @vitest-environment node
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it, vi } from 'vitest';

import useVersionSelection from '../src/components/use-version-selection';

const { listReleaseAgentBriefMock } = vi.hoisted(() => ({
  listReleaseAgentBriefMock: vi.fn(),
}));

vi.mock('@/api/modules/pkg', () => ({
  PackageService: {
    ListReleaseAgentBrief: listReleaseAgentBriefMock,
    ListReleasePluginBrief: vi.fn(),
    ListReleaseProxyBrief: vi.fn(),
  },
}));

const frontRoot = resolve(__dirname, '..');
const readSource = (relativePath: string) => readFileSync(resolve(frontRoot, relativePath), 'utf-8');

describe('agent install version selection', () => {
  it('matches exact os_arch keys so aix_ppc does not pull in aix_ppc64', async () => {
    listReleaseAgentBriefMock.mockResolvedValue({
      total: 3,
      items: [
        { os_type: 'aix', cpu_arch: 'ppc', version: '2.1.0', enabled: true, as_default: true },
        { os_type: 'aix', cpu_arch: 'ppc64', version: '2.2.0', enabled: true, as_default: true },
        { os_type: 'linux', cpu_arch: 'amd64', version: '2.3.0', enabled: true, as_default: true },
      ],
    });

    const single = useVersionSelection({
      data: [{ os: 'aix_ppc', version: '' }],
      batch: false,
      releaseType: 'agent',
      isCrossPageSelection: false,
      pluginPkgName: '',
    });
    await single.initialize();

    expect(single.osVersions.value?.map(item => item.name)).toEqual(['aix_ppc']);
    expect(single.getSelectedVersions()).toEqual([
      { os_type: 'aix', cpu_arch: 'ppc', version: '2.1.0' },
    ]);

    const crossPage = useVersionSelection({
      data: [],
      batch: true,
      releaseType: 'agent',
      isCrossPageSelection: true,
      pluginPkgName: '',
    });
    await crossPage.initialize();

    expect(crossPage.osVersions.value?.map(item => item.name)).toEqual([
      'aix_ppc',
      'aix_ppc64',
      'linux_amd64',
    ]);
  });

  it('derives agent install and reinstall platform rows dynamically from enabled releases', () => {
    for (const file of ['src/pages/node/agent/setup.vue', 'src/pages/node/agent/import.vue']) {
      const source = readSource(file);
      expect(source).toContain('ListReleaseAgentBrief');
      expect(source).not.toContain('os: \'darwin_amd64\'');
      expect(source).not.toContain('os: \'windows_amd64\'');
    }
  });
});
