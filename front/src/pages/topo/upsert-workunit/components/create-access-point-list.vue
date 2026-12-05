<template>
  <div
    v-for="(accessPoint, index) in data"
    :key="accessPoint.accesspoint_id >= 0 ? `saved-${accessPoint.accesspoint_id}` : `new-${index}`"
    class="w-[489px] bg-[#F5F7FA] relative py-[24px] mb-[12px]">
    <!-- 删除接入点 -->
    <i
      class="nodeman-icon nc-delete absolute top-[11px] right-[11px]
        text-[24px] text-[#979BA5] cursor-pointer z-10"
      @click="handleDeleteAccessPoint(index)">
    </i>
    <CreateAccessPoint
      :index="index"
      v-model:data="data[index]">
    </CreateAccessPoint>
  </div>
  <div
    class="bg-[#F0F5FF] border-dashed border-2 border-[#A3C5FD] text-[#3A84FF]
      w-[489px] h-[32px] flex items-center justify-center cursor-pointer"
    @click="handleCreateAccessPoint">
    <i class="nodeman-icon nc-plus-line mr-[7px]"></i>
    <span class="text-[12px]">
      {{ $t('topoManager.workUnit.form.createAccessPoint') }}
    </span>
  </div>
</template>

<script lang="ts" setup>
import { InfoBox } from 'bkui-vue';
import { cloneDeep, isEqual } from 'lodash';
import { useI18n } from 'vue-i18n';

import CreateAccessPoint from './create-access-point.vue';

const data = defineModel<AccessPoint[]>('accessPoints', { required: true });
const { t } = useI18n();

const initData: AccessPoint = {
  accesspoint_id: -1,
  tenant_id: '',
  accesspoint_name: '',
  bk_networkarea_id: 0,
  endpoints: {
    cluster: [''],
    file: [''],
    data: [''],
  },
};

const handleDeleteAccessPoint = async (index: number) => {
  if (!isEqual(data.value[index], initData)) {
    InfoBox({
      title: t('topoManager.workUnit.form.deleteTips'),
      onConfirm: () => {
        data.value.splice(index, 1);
      },
      cancelText: t('action.cancel'),
    });
  } else {
    data.value.splice(index, 1);
  }
};

const handleCreateAccessPoint = () => {
  data.value.push(cloneDeep(initData));
};

</script>
