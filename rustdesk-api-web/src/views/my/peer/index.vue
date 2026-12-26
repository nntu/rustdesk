<template>
  <div>
    <el-card class="list-query" shadow="hover">
      <el-form inline label-width="150px">
        <el-form-item label="ID">
          <el-input v-model="listQuery.id" clearable/>
        </el-form-item>
        <el-form-item :label="T('Hostname')">
          <el-input v-model="listQuery.hostname" clearable/>
        </el-form-item>
        <el-form-item :label="T('LastOnlineTime')">
          <el-select v-model="listQuery.time_ago" clearable>
            <el-option
                v-for="item in timeFilters"
                :key="item.value"
                :label="item.text"
                :value="item.value"
                :disabled="item.value === 0"
            ></el-option>
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handlerQuery">{{ T('Filter') }}</el-button>
          <el-button type="success" @click="toExport">{{ T('Export') }}</el-button>
          <!--          <el-button type="danger" @click="toBatchDelete">{{ T('BatchDelete') }}</el-button>-->
          <el-button type="primary" @click="toBatchAddToAB">{{ T('BatchAddToAB') }}</el-button>
          <el-switch v-model="useVirtualTable" inline-prompt active-text="V2" inactive-text="Classic" style="margin-left: 12px;" />

        </el-form-item>
      </el-form>
    </el-card>
    <el-card class="list-body" shadow="hover">
      <div v-if="useVirtualTable" style="height: 540px; width: 100%;" v-loading="listRes.loading">
        <el-auto-resizer>
          <template #default="{ height, width }">
            <el-table-v2
              :columns="v2Columns"
              :data="listRes.list"
              :width="width"
              :height="height"
              :row-height="50"
              fixed
            />
          </template>
        </el-auto-resizer>
      </div>
      <el-table v-else :data="listRes.list" v-loading="listRes.loading" border size="small" @selection-change="handleSelectionChange">
        <el-table-column type="selection" width="44" align="center"/>
        <el-table-column prop="id" label="ID" min-width="145">
          <template #default="{row}">
            <div class="cell-stack">
              <span class="cell-main">{{ row.id }} <el-icon class="copy-icon" @click="handleClipboard(row.id, $event)"><CopyDocument/></el-icon></span>
              <span v-if="row.alias" class="cell-sub">{{ row.alias }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="hostname" :label="T('Hostname')" min-width="165" show-overflow-tooltip>
          <template #default="{row}">
            <div class="cell-stack">
              <span class="cell-main">{{ row.hostname || '—' }}</span>
              <span class="cell-sub">{{ row.username || '—' }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="os" :label="T('Os')" min-width="150" show-overflow-tooltip>
          <template #default="{row}">
            <div class="cell-stack">
              <span class="cell-main">{{ row.os || '—' }}</span>
              <span v-if="row.version" class="cell-sub">v{{ row.version }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="last_online_time" :label="T('LastOnlineTime')" min-width="155">
          <template #default="{row}">
            <div class="cell-stack">
              <div class="last_oline_time" style="justify-content:flex-start;">
                <span class="dot" :class="{red: !row.hbbs_online && timeDis(row.last_online_time) >= 60, green: row.hbbs_online || timeDis(row.last_online_time) < 60}"></span>
                <span>{{ row.last_online_time ? timeAgo(row.last_online_time * 1000) : '-' }}</span>
              </div>
              <span class="cell-sub">{{ row.last_online_ip || '—' }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column :label="T('Actions')" align="center" width="220" class-name="table-actions">
          <template #default="{row}">
            <div style="display:inline-flex;align-items:center;gap:6px;">
              <el-button size="small" type="success" @click="connectByClient(row.id)">{{ T('Link') }}</el-button>
              <el-button size="small" @click="toView(row)">{{ T('Details') || 'Chi tiết' }}</el-button>
              <el-dropdown trigger="click">
                <el-button size="small">▾</el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item v-if="appStore.setting.appConfig.web_client" @click="toWebClientLink(row)">Web Client</el-dropdown-item>
                    <el-dropdown-item @click="viewRemotePassword(row)">{{ T('ViewRemotePassword') }}</el-dropdown-item>
                    <el-dropdown-item @click="toAddressBook(row)">{{ T('AddToAddressBook') }}</el-dropdown-item>
                    <el-dropdown-item @click="toView(row)">{{ T('View') }}</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
    <el-card class="list-page" shadow="hover">
      <el-pagination background
                     layout="prev, pager, next, sizes, jumper"
                     :page-sizes="[10,20,50,100]"
                     v-model:page-size="listQuery.page_size"
                     v-model:current-page="listQuery.page"
                     :total="listRes.total">
      </el-pagination>
    </el-card>
    <el-dialog v-model="formVisible" :title="T('Information')" width="800" :style="{ textAlign: 'center' }">
      <el-form class="dialog-form" ref="form" :model="formData" label-width="120px">
        <el-form-item label="ID" prop="id">
          <el-input v-model="formData.id" disabled></el-input>
        </el-form-item>
        <el-form-item :label="T('Username')" prop="username">
          <el-input v-model="formData.username" disabled></el-input>
        </el-form-item>
        <el-form-item :label="T('Hostname')" prop="hostname">
          <el-input v-model="formData.hostname" disabled></el-input>
        </el-form-item>
        <el-form-item label="CPU" prop="cpu">
          <el-input v-model="formData.cpu" disabled></el-input>
        </el-form-item>
        <el-form-item :label="T('Memory')" prop="memory">
          <el-input v-model="formData.memory" disabled></el-input>
        </el-form-item>
        <el-form-item :label="T('Os')" prop="os">
          <el-input v-model="formData.os" disabled></el-input>
        </el-form-item>
        <el-form-item :label="T('Uuid')" prop="uuid">
          <el-input v-model="formData.uuid" disabled></el-input>
        </el-form-item>
        <el-form-item :label="T('Version')" prop="version">
          <el-input v-model="formData.version" disabled></el-input>
        </el-form-item>
      </el-form>
    </el-dialog>

    <el-dialog v-model="ABFormVisible" width="800" :title="T('Create')">
      <el-form class="dialog-form" ref="form" :model="ABFormData" label-width="120px">
        <el-form-item :label="T('AddressBookName')" required prop="collection_id">
          <el-select v-model="ABFormData.collection_id" clearable @change="changeCollectionForUpdate">
            <el-option :value="0" :label="T('MyAddressBook')"></el-option>
            <el-option v-for="c in collectionListResForUpdate.list" :key="c.id" :label="c.name" :value="c.id"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="ID" prop="id" required>
          <el-input v-model="ABFormData.id"></el-input>
        </el-form-item>
        <el-form-item :label="T('Username')" prop="username">
          <el-input v-model="ABFormData.username"></el-input>
        </el-form-item>
        <el-form-item :label="T('Alias')" prop="alias">
          <el-input v-model="ABFormData.alias"></el-input>
        </el-form-item>
        <el-form-item :label="T('Hostname')" prop="hostname">
          <el-input v-model="ABFormData.hostname"></el-input>
        </el-form-item>
        <el-form-item :label="T('Platform')" prop="platform">
          <el-select v-model="ABFormData.platform">
            <el-option
                v-for="item in ABPlatformList"
                :key="item.value"
                :label="item.label"
                :value="item.value"
            ></el-option>
          </el-select>
        </el-form-item>

        <el-form-item :label="T('Tags')" prop="tags">
          <el-select v-model="ABFormData.tags" multiple>
            <el-option
                v-for="item in tagListRes.list"
                :key="item.name"
                :label="item.name"
                :value="item.name"
            ></el-option>
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button @click="ABFormVisible = false">{{ T('Cancel') }}</el-button>
          <el-button @click="ABSubmit" type="primary">{{ T('Submit') }}</el-button>
        </el-form-item>
      </el-form>
    </el-dialog>

    <el-dialog v-model="batchABFormVisible" width="800" :title="T('Create')">
      <el-form class="dialog-form" ref="form" :model="batchABFormData" label-width="120px">
        <el-form-item :label="T('AddressBookName')" required prop="collection_id">
          <el-select v-model="batchABFormData.collection_id" clearable @change="changeCollectionForBatchCreateAB">
            <el-option :value="0" :label="T('MyAddressBook')"></el-option>
            <el-option v-for="c in collectionListResForUpdate.list" :key="c.id" :label="c.name" :value="c.id"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item :label="T('Tags')" prop="tags">
          <el-select v-model="batchABFormData.tags" multiple>
            <el-option
                v-for="item in tagListRes.list"
                :key="item.name"
                :label="item.name"
                :value="item.name"
            ></el-option>
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button @click="batchABFormVisible = false">{{ T('Cancel') }}</el-button>
          <el-button @click="submitBatchAddToAB" type="primary">{{ T('Submit') }}</el-button>
        </el-form-item>
      </el-form>
    </el-dialog>
  </div>
</template>

<script setup>
  import { computed, h, onActivated, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
  import { subscribePeerOnline } from '@/utils/sse'
  import { list } from '@/api/my/peer'
  import { ElButton, ElCheckbox, ElDropdown, ElDropdownItem, ElDropdownMenu, ElIcon, ElMessage, ElMessageBox } from 'element-plus'
  import { toWebClientLink } from '@/utils/webclient'
  import { T } from '@/utils/i18n'
  import { timeAgo } from '@/utils/time'
  import { jsonToCsv, downBlob } from '@/utils/file'
  import { useRepositories as useABRepositories } from '@/views/address_book/index'
  import { useAppStore } from '@/store/app'
  import { connectByClient } from '@/utils/peer'
  import { CopyDocument } from '@element-plus/icons-vue'
  import { handleClipboard } from '@/utils/clipboard'
  import { batchCreateFromPeers, list as abList } from '@/api/my/address_book'
  import { showRemotePasswordDialog } from '@/utils/remotePassword'
  import { showPeerDetailModal } from '@/utils/peerDetailModal'

  const useVirtualTable = ref(true)
  const appStore = useAppStore()
  const listRes = reactive({
    list: [], total: 0, loading: false,
  })
  const listQuery = reactive({
    page: 1,
    page_size: 10,
    time_ago: null,
    id: '',
    hostname: '',
  })

  const getList = async () => {
    listRes.loading = true
    const res = await list(listQuery).catch(_ => false)
    listRes.loading = false
    if (res) {
      listRes.list = res.data.list
      listRes.total = res.data.total
    }
  }
  const handlerQuery = () => {
    if (listQuery.page === 1) {
      getList()
    } else {
      listQuery.page = 1
    }
  }

  /*const del = async (row) => {
    const cf = await ElMessageBox.confirm(T('Confirm?', { param: T('Delete') }), {
      confirmButtonText: T('Confirm'),
      cancelButtonText: T('Cancel'),
      type: 'warning',
    }).catch(_ => false)
    if (!cf) {
      return false
    }

    const res = await remove({ row_id: row.row_id }).catch(_ => false)
    if (res) {
      ElMessage.success(T('OperationSuccess'))
      getList()
    }
  }*/
  onMounted(getList)
  onActivated(getList)

  watch(() => listQuery.page, getList)

  watch(() => listQuery.page_size, handlerQuery)

  const formVisible = ref(false)
  const formData = reactive({
    row_id: 0,
    cpu: '',
    hostname: '',
    id: '',
    memory: '',
    os: '',
    username: '',
    uuid: '',
    version: '',
  })

  const toView = (row) => {
    showPeerDetailModal(row, {
      onConnect: connectByClient,
      isOnline: Boolean(row.hbbs_online || timeDis(row.last_online_time) < 60),
    })
  }

  const viewRemotePassword = async (row) => {
    const res = await abList({ id: row.id, page: 1, page_size: 20 }).catch(() => false)
    if (!res || !res.data.list.length) {
      ElMessage.warning(T('NoRemotePassword') || 'Khong co mat khau remote. Hay chay deploy hoac them vao Address Book.')
      return
    }
    const entry = res.data.list.find(item => item.hash || item.password) || res.data.list[0]
    showRemotePasswordDialog(entry.hash || entry.password, {
      id: row.id,
      hostname: row.hostname,
      alias: entry.alias,
    })
  }

  const timeDis = (time) => {
    let now = new Date().getTime()
    let after = new Date(time * 1000).getTime()
    return (now - after) / 1000
  }

  const formatDeployedAt = (ts) => {
    if (!ts) return '-'
    return new Date(ts * 1000).toLocaleString()
  }

  const timeFilters = computed(() => [
    { text: T('MinutesLess', { param: 1 }, 1), value: -60 },
    { text: T('HoursLess', { param: 1 }, 1), value: -3600 },
    { text: T('DaysLess', { param: 1 }, 1), value: -86400 },
    { text: '---------', value: 0 },
    { text: T('MinutesAgo', { param: 1 }, 1), value: 60 },
    { text: T('HoursAgo', { param: 1 }, 1), value: 3600 },
    { text: T('DaysAgo', { param: 1 }, 1), value: 86400 },
    { text: T('MonthsAgo', { param: 1 }, 1), value: 2592000 },
    // { text: T('YearsAgo', { param: 1 }, 1), value: 31536000 },
  ])

  const toExport = async () => {
    const q = { ...listQuery }
    q.page_size = 10000
    q.page = 1
    const res = await list(q).catch(_ => false)
    if (res) {
      const data = res.data.list.map(item => {
        item.last_online_time = item.last_online_time ? new Date(item.last_online_time * 1000).toLocaleString() : '-'
        delete item.user_id
        delete item.user
        return item
      })
      const csv = jsonToCsv(data)
      downBlob(csv, 'peers.csv')
    }
  }

  const {
    platformList: ABPlatformList,
    formVisible: ABFormVisible,
    formData: ABFormData,
    collectionListResForUpdate,
    getCollectionListForUpdate,
    tagListRes,
    changeCollectionForUpdate,
    submit: ABSubmit,
    fromPeer,
  } = useABRepositories('my')
  onMounted(getCollectionListForUpdate)
  const toAddressBook = (peer) => {
    fromPeer(peer)
    ABFormVisible.value = true
  }

  const multipleSelection = ref([])
  const handleSelectionChange = (val) => {
    multipleSelection.value = val
  }
  /*const toBatchDelete = async () => {
    if (!multipleSelection.value.length) {
      ElMessage.warning(T('PleaseSelectData'))
      return false
    }
    const cf = await ElMessageBox.confirm(T('Confirm?', { param: T('BatchDelete') }), {
      confirmButtonText: T('Confirm'),
      cancelButtonText: T('Cancel'),
      type: 'warning',
    }).catch(_ => false)
    if (!cf) {
      return false
    }

    const res = await batchRemove({ row_ids: multipleSelection.value.map(i => i.row_id) }).catch(_ => false)
    if (res) {
      ElMessage.success(T('OperationSuccess'))
      getList()
    }
  }*/

  const batchABFormVisible = ref(false)
  const toBatchAddToAB = () => {
    batchABFormVisible.value = true
  }
  const batchABFormData = ref({
    collection_id: 0,
    tags: [],
    peer_ids: [],
  })
  const changeCollectionForBatchCreateAB = (val) => {
    batchABFormData.value.tags = []
    changeCollectionForUpdate(val)
  }
  const submitBatchAddToAB = async () => {
    if (multipleSelection.value.length === 0) {
      ElMessage.warning(T('PleaseSelectData'))
      return false
    }
    batchABFormData.value.peer_ids = multipleSelection.value.map(i => i.row_id)
    if (!batchABFormData.value.peer_ids.length) {
      ElMessage.warning(T('PleaseSelectData'))
      return false
    }

    const res = await batchCreateFromPeers(batchABFormData.value).catch(_ => false)
    if (res) {
      ElMessage.success(T('OperationSuccess'))
      batchABFormVisible.value = false
    }
  }

  const isRowSelected = (row) => multipleSelection.value.some((i) => i.row_id === row.row_id)
  const toggleRowSelection = (row, checked) => {
    if (checked) {
      if (!isRowSelected(row)) {
        multipleSelection.value = [...multipleSelection.value, row]
      }
    } else {
      multipleSelection.value = multipleSelection.value.filter((i) => i.row_id !== row.row_id)
    }
  }
  const allRowsSelected = computed(() => listRes.list.length > 0 && listRes.list.every((r) => isRowSelected(r)))
  const someRowsSelected = computed(() => listRes.list.some((r) => isRowSelected(r)) && !allRowsSelected.value)
  const toggleAllRows = (checked) => {
    multipleSelection.value = checked ? [...listRes.list] : []
  }

  const v2Columns = computed(() => [
    {
      key: 'selection',
      width: 44,
      align: 'center',
      headerCellRenderer: () =>
        h(ElCheckbox, {
          modelValue: allRowsSelected.value,
          indeterminate: someRowsSelected.value,
          'onUpdate:modelValue': toggleAllRows,
        }),
      cellRenderer: ({ rowData }) =>
        h(ElCheckbox, {
          modelValue: isRowSelected(rowData),
          'onUpdate:modelValue': (val) => toggleRowSelection(rowData, val),
        }),
    },
    {
      key: 'id',
      dataKey: 'id',
      title: 'ID',
      width: 155,
      cellRenderer: ({ rowData }) =>
        h('div', { class: 'cell-stack' }, [
          h('span', { class: 'cell-main' }, [
            h('span', null, rowData.id),
            h(
              ElIcon,
              { class: 'copy-icon', onClick: (e) => handleClipboard(rowData.id, e) },
              () => h(CopyDocument),
            ),
          ]),
          rowData.alias ? h('span', { class: 'cell-sub' }, rowData.alias) : null,
        ]),
    },
    {
      key: 'hostname',
      dataKey: 'hostname',
      title: T('Hostname'),
      width: 175,
      cellRenderer: ({ rowData }) =>
        h('div', { class: 'cell-stack' }, [
          h('span', { class: 'cell-main' }, rowData.hostname || '—'),
          h('span', { class: 'cell-sub' }, rowData.username || '—'),
        ]),
    },
    {
      key: 'os',
      dataKey: 'os',
      title: T('Os'),
      width: 165,
      cellRenderer: ({ rowData }) =>
        h('div', { class: 'cell-stack' }, [
          h('span', { class: 'cell-main' }, rowData.os || '—'),
          rowData.version ? h('span', { class: 'cell-sub' }, `v${rowData.version}`) : null,
        ]),
    },
    {
      key: 'last_online_time',
      dataKey: 'last_online_time',
      title: T('LastOnlineTime'),
      width: 165,
      cellRenderer: ({ rowData }) =>
        h('div', { class: 'cell-stack' }, [
          h('div', { class: 'last_oline_time', style: 'justify-content:flex-start;' }, [
            h('span', {
              class: ['dot', (rowData.hbbs_online || timeDis(rowData.last_online_time) < 60) ? 'green' : 'red'],
            }),
            h('span', null, rowData.last_online_time ? timeAgo(rowData.last_online_time * 1000) : '-'),
          ]),
          h('span', { class: 'cell-sub' }, rowData.last_online_ip || '—'),
        ]),
    },
    {
      key: 'actions',
      title: T('Actions'),
      width: 220,
      fixed: 'right',
      align: 'center',
      cellRenderer: ({ rowData }) =>
        h('div', { style: 'display:inline-flex;align-items:center;gap:6px;' }, [
          h(
            ElButton,
            { size: 'small', type: 'success', onClick: () => connectByClient(rowData.id) },
            () => T('Link'),
          ),
          h(
            ElButton,
            { size: 'small', onClick: () => toView(rowData) },
            () => T('Details') || 'Chi tiết',
          ),
          h(
            ElDropdown,
            { trigger: 'click' },
            {
              default: () => h(ElButton, { size: 'small' }, () => '▾'),
              dropdown: () =>
                h(ElDropdownMenu, null, () =>
                  [
                    appStore.setting.appConfig.web_client
                      ? h(ElDropdownItem, { onClick: () => toWebClientLink(rowData) }, () => 'Web Client')
                      : null,
                    h(ElDropdownItem, { onClick: () => viewRemotePassword(rowData) }, () => T('ViewRemotePassword')),
                    h(ElDropdownItem, { onClick: () => toAddressBook(rowData) }, () => T('AddToAddressBook')),
                    h(ElDropdownItem, { onClick: () => toView(rowData) }, () => T('View')),
                  ].filter(Boolean),
                ),
            },
          ),
        ]),
    },
  ])

  let closePeerSSE = null
  onMounted(() => {
    closePeerSSE = subscribePeerOnline(() => listRes.list)
  })
  onBeforeUnmount(() => {
    closePeerSSE?.()
  })

</script>

<style scoped lang="scss">
.list-query .el-select {
  --el-select-width: 180px;
}

.last_oline_time {
  display: flex;
  justify-content: center;
  align-items: center;
}

.dot {
  width: 6px;
  height: 6px;
  display: inline-block;
  border-radius: 50%;
  margin-right: 6px;

  &.red {
    background-color: red;
  }

  &.green {
    background-color: green;
  }
}

.cell-stack {
  display: flex;
  flex-direction: column;
  gap: 2px;
  line-height: 1.3;
}

.cell-main {
  font-weight: 500;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.cell-sub {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.copy-icon {
  cursor: pointer;
  color: var(--el-text-color-secondary);
  &:hover {
    color: var(--el-color-primary);
  }
}
</style>
