<template>
  <Upload
    class="p-[24px] min-h-[220px]"
    ref="uploader"
    type="formdata"
    :url="url"
    :size="1000"
    :multiple="false"
    :limit="1"
    with-credentials
    :before-upload="handleBeforeUpload"
    :custom-request="handleUpload"
  >
    <template #file="{ file }">
      <div class="relative flex w-full">
        <div class="w-[32px] h-full">
          <i class="nodeman-icon nc-package-2 text-[32px]"></i>
        </div>
        <div class="ml-[10px] flex-1">
          <div class="text-[12px]">{{ file.name }}</div>
          <div
            class="text-[12px] text-[#2DCB56] flex items-center"
            v-if="curFile.status === 'success'"
          >
            <i class="nodeman-icon nc-check-small text-[22px]"></i>
            <span>{{ t('pkgUpload.uploadSuccess') }}</span>
          </div>
          <div
            class="text-[#FF5656] text-[12px]"
            v-else-if="curFile.status === 'failed'"
          >
            {{ curFile.message }}
          </div>
          <div v-else>
            <Progress :percent="curFile.progress" :size="'small'" />
          </div>
        </div>
        <div
          class="absolute right-[12px] h-full flex items-center"
          v-if="curFile.status"
        >
          <span
            class="text-[12px]"
            v-if="['success', 'existed'].includes(curFile.status)"
          >{{ bytesToMegabytes(file.size) }}</span
          >
          <template v-if="curFile.status === 'failed'">
            <Button @click="handleOverwrite" text>
              <right-turn-line fill="#979BA5" />
            </Button>
            <Button @click="handleDelete" text>
              <i class="nodeman-icon nc-delete-3 text-[#979BA5] ml-[15px]"></i>
            </Button>
          </template>
        </div>
      </div>
    </template>
    <template #tip>
      <div class="flex items-center gap-[3px]">
        <span>{{ $t('components.uploadExcel.tip') }}</span>
        <Button text theme="primary" :loading="downloadLoading" @click="handleDownload">
          {{ $t('components.uploadExcel.templateFile') }}
        </Button>
      </div>
    </template>
  </Upload>
</template>
<script lang="ts" setup>
import { Button, Message, PopConfirm, Progress, Upload } from 'bkui-vue';
import { RightTurnLine } from 'bkui-vue/lib/icon';
import { computed, reactive, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute } from 'vue-router';

import { resolveApiURL } from '@/common/site';
import { bytesToMegabytes } from '@/common/util';

const { t } = useI18n();
const emit = defineEmits(['upload', 'cancel', 'loading']);
const props = withDefaults(defineProps<{
  type?: 'agent' | 'proxy' | 'ops';
}>(), {
  type: 'agent',
});
const uploader = ref(null);
const tenantId = window.PROJECT_CONFIG.BK_TENANT || 'single';
const templatePath = computed(() => (props.type === 'ops' ? 'ops_template' : `${props.type}_install_template`));
const url = computed(() => resolveApiURL(`/api/v3/excel/${templatePath.value}/parse`));
const downloadUrl = computed(() => resolveApiURL(`/api/v3/excel/${templatePath.value}/download`));
const downloadFileName = computed(() => `bk_nodemgr_${templatePath.value}.xlsx`);
const downloadLoading = ref(false);
const curFile = reactive({
  file: null as File | null,
  progress: 0,
  status: '',
  data: null,
  message: '',
});

const handleBeforeUpload = (file: File, fileList: File[]) => {
  const whiteList = ['xlsx'];
  const AllFiles = fileList.filter(v => whiteList.includes(v.name.substring(file.name.lastIndexOf('.') + 1)));
  if (AllFiles.length !== fileList.length) {
    fileList.pop();
    Message({
      theme: 'warning',
      message: t('components.uploadExcel.tip'),
    });
    return false;
  }
  curFile.file = file;
  return true;
};
const overwrite = ref(false);
const handleUpload = () => {
  const formData = new FormData();

  // 添加元数据
  const metadata = JSON.stringify({ key: '', value: '' });
  formData.append('metadata', metadata);
  if (overwrite.value) {
    curFile.status = '';
    curFile.progress = 0;
    curFile.data = null;
  }
  formData.append('file', curFile.file as File);
  formData.append('filename', curFile.file?.name as string);

  const xhr = new XMLHttpRequest();
  xhr.open('POST', url.value, true);
  xhr.setRequestHeader('X-Bk-Tenant-Id', tenantId);

  // 上传进度事件监听器
  xhr.upload.onprogress = (event) => {
    if (event.lengthComputable) {
      const progress = (event.loaded / event.total) * 100;
      curFile.progress = progress;
      if (progress === 100) {
        emit('loading', true);
      }
    }
  };

  xhr.onload = () => {
    emit('loading', false);
    if (xhr.status >= 200 && xhr.status < 300) {
      const response = JSON.parse(xhr.responseText);
      if (response.code === 0) {
        curFile.status = 'success';
        curFile.data = response.data;
        emit('upload', response.data);
      } else {
        curFile.status = 'failed';
        const showMessageData = response.message || response.error?.message || '';
        curFile.message = showMessageData;
        Message({
          theme: 'error',
          message: {
            code: response.code ?? response.status,
            overview: showMessageData,
            suggestion: '',
            type: 'key-value',
          },
        });
        emit('upload', null);
      }
    } else {
      curFile.message = xhr.statusText;
      curFile.status = 'failed';
      const parsed = (() => { try { return JSON.parse(xhr.responseText); } catch { return {}; } })();
      const showMessageData = parsed?.message || parsed?.error?.message || xhr.statusText || '';
      Message({
        theme: 'error',
        message: {
          code: xhr.status,
          overview: showMessageData,
          suggestion: '',
          type: 'key-value',
          details: {
            code: parsed?.code,
            message: parsed?.error?.details?.[0]?.message ?? showMessageData,
            url: xhr.responseURL,
          },
        },
      });
      emit('upload', null);
    }
  };

  // 错误处理
  xhr.onerror = () => {
    curFile.message = t('components.uploadExcel.error');
    Message({
      theme: 'error',
      message: {
        code: 0,
        overview: t('components.uploadExcel.error'),
        suggestion: '',
        type: 'key-value',
      },
    });
    emit('upload', null);
  };

  xhr.send(formData);
};
const handleOverwrite = () => {
  overwrite.value = true;
  handleUpload();
};
const handleCancel = () => {
  emit('cancel');
};
const handleDelete = () => {
  curFile.data = null;
  uploader.value?.handleRemove(curFile);
};

const handleDownload = async () => {
  downloadLoading.value = true;
  try {
    const response = await window.fetch(downloadUrl.value, {
      method: 'POST',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        'X-Bk-Tenant-Id': tenantId,
      },
      body: '{}',
    });
    if (!response.ok) {
      const parsed = await response.json().catch(() => ({}));
      Message({
        theme: 'error',
        message: parsed?.message || parsed?.error?.message || response.statusText || t('components.uploadExcel.error'),
      });
      return;
    }

    const blob = await response.blob();
    const objectUrl = window.URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = objectUrl;
    link.download = downloadFileName.value;
    document.body.appendChild(link);
    link.click();
    link.remove();
    window.URL.revokeObjectURL(objectUrl);
  } catch (error) {
    console.error('Download excel template error:', error);
    Message({ theme: 'error', message: t('components.uploadExcel.error') });
  } finally {
    downloadLoading.value = false;
  }
};

defineExpose({
  curFile,
  handleDelete,
});
</script>
