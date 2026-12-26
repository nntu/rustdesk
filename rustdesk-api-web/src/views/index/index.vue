<template>
  <div class="dashboard" v-loading="loading && !data">
    <!-- Header -->
    <div class="dash-header">
      <div>
        <h1 class="dash-title">{{ T('DashboardGreeting', { name: displayName }) }}</h1>
        <p class="dash-subtitle">{{ T('DashboardSubtitle') }}</p>
      </div>
      <div class="dash-actions">
        <el-select v-model="refreshMs" size="small" style="width: 130px" @change="resetTimer">
          <el-option :label="T('AutoRefreshOff')" :value="0" />
          <el-option label="30s" :value="30000" />
          <el-option label="60s" :value="60000" />
        </el-select>
        <el-button size="small" :icon="Refresh" :loading="loading" @click="fetchDashboard">
          {{ T('Refresh') }}
        </el-button>
      </div>
    </div>

    <!-- KPI Cards -->
    <div class="kpi-grid">
      <el-card shadow="hover" class="kpi-card clickable" @click="goTo(isAdmin ? '/user/peer' : '/my/peer')">
        <div class="kpi-top">
          <span class="kpi-label">{{ T('OnlineDevices') }}</span>
          <el-icon class="kpi-icon"><Monitor /></el-icon>
        </div>
        <div class="kpi-value">
          <span class="online-num">{{ displayOnline }}</span>
          <span class="total-num"> / {{ data?.devices_total ?? 0 }}</span>
        </div>
        <div class="kpi-sub">{{ T('TotalDevicesCount', { count: data?.devices_total ?? 0 }) }}</div>
      </el-card>

      <el-card shadow="hover" class="kpi-card clickable" @click="goTo(isAdmin ? '/user/auditConn' : '/my/peer')">
        <div class="kpi-top">
          <span class="kpi-label">{{ T('Connections24h') }}</span>
          <el-icon class="kpi-icon"><Connection /></el-icon>
        </div>
        <div class="kpi-value">{{ data?.connections_24h ?? 0 }}</div>
        <div class="kpi-sub">{{ T('ActiveConnectionsCount', { count: data?.active_connections ?? 0 }) }}</div>
        <Sparkline :values="connSeries" color="#10b981" :label="T('Connections24h')" class="kpi-spark" />
      </el-card>

      <el-card shadow="hover" class="kpi-card clickable" @click="goTo(isAdmin ? '/user/loginLog' : '/my/loginLog')">
        <div class="kpi-top">
          <span class="kpi-label">{{ T('Logins24h') }}</span>
          <el-icon class="kpi-icon"><Clock /></el-icon>
        </div>
        <div class="kpi-value">{{ data?.logins_24h ?? 0 }}</div>
        <div class="kpi-sub">{{ T('Last24Hours') }}</div>
        <Sparkline :values="loginSeries" color="#2563eb" :label="T('Logins24h')" class="kpi-spark" />
      </el-card>

      <el-card
        shadow="hover"
        class="kpi-card clickable"
        @click="goTo(isAdmin ? '/user/index' : '/my/address_book')"
      >
        <div class="kpi-top">
          <span class="kpi-label">{{ isAdmin ? T('Users') : T('AddressBooks') }}</span>
          <el-icon class="kpi-icon"><User v-if="isAdmin" /><Notebook v-else /></el-icon>
        </div>
        <div class="kpi-value">{{ isAdmin ? (data?.users_total ?? 0) : (data?.address_books_total ?? 0) }}</div>
        <div class="kpi-sub">
          {{ isAdmin ? T('AddressBooksCount', { count: data?.address_books_total ?? 0 }) : T('PersonalAddressBooks') }}
        </div>
      </el-card>
    </div>

    <!-- Health & Quick Info -->
    <div class="mid-grid">
      <el-card v-if="isAdmin && data?.health" shadow="hover" class="panel-card">
        <template #header>
          <div class="card-header">
            <span class="card-title">{{ T('ServerHealth') }}</span>
            <el-link type="primary" :underline="false" @click="goTo('/user/serverCmd')">{{ T('Details') }}</el-link>
          </div>
        </template>
        <div class="health-list">
          <div class="health-row">
            <div class="health-info">
              <div class="health-name">ID Server (hbbs)</div>
              <div class="health-meta">
                {{ data.health.hbbs.address }}
                <template v-if="data.health.hbbs.latency_ms != null"> · {{ data.health.hbbs.latency_ms }} ms</template>
                <template v-if="data.health.hbbs.error"> · {{ data.health.hbbs.error }}</template>
              </div>
            </div>
            <el-tag :type="data.health.hbbs.status === 'up' ? 'success' : 'danger'" size="small">
              {{ data.health.hbbs.status.toUpperCase() }}
            </el-tag>
          </div>
          <div class="health-row">
            <div class="health-info">
              <div class="health-name">Relay Server (hbbr)</div>
              <div class="health-meta">
                {{ data.health.hbbr.address }}
                <template v-if="data.health.hbbr.latency_ms != null"> · {{ data.health.hbbr.latency_ms }} ms</template>
                <template v-if="data.health.hbbr.error"> · {{ data.health.hbbr.error }}</template>
              </div>
            </div>
            <el-tag :type="data.health.hbbr.status === 'up' ? 'success' : 'danger'" size="small">
              {{ data.health.hbbr.status.toUpperCase() }}
            </el-tag>
          </div>
          <div class="health-row">
            <span class="health-meta">{{ T('PresenceSource') }}</span>
            <el-tag size="small" type="info">{{ data.health.presence_source }}</el-tag>
          </div>
        </div>
      </el-card>

      <el-card shadow="hover" class="panel-card" :class="{ 'full-span': !isAdmin }">
        <template #header>
          <div class="card-header">
            <span class="card-title">{{ T('QuickActions') }}</span>
          </div>
        </template>
        <div class="quick-links">
          <el-button @click="goTo('/my/peer')">{{ T('MyPeer') }}</el-button>
          <el-button @click="goTo('/my/address_book')">{{ T('AddressBooks') }}</el-button>
          <el-button @click="goTo('/my/client_config')">{{ T('ClientConfig') }}</el-button>
          <el-button v-if="isAdmin" type="primary" plain @click="goTo('/user/peer')">{{ T('PeerManage') }}</el-button>
          <el-button v-if="isAdmin" type="primary" plain @click="goTo('/user/serverCmd')">{{ T('ServerCmd') }}</el-button>
        </div>
        <div v-if="data?.version" class="version-bar">
          <span>{{ data.version.panel }}</span>
          <span>·</span>
          <span>{{ data.version.go }}</span>
        </div>
      </el-card>
    </div>

    <!-- Active Connections -->
    <el-card v-if="isAdmin" shadow="hover" class="panel-card">
      <template #header>
        <div class="card-header">
          <span class="card-title">{{ T('ActiveConnectionsTitle') }}</span>
          <el-link type="primary" :underline="false" @click="goTo('/user/auditConn')">{{ T('ViewAll') }}</el-link>
        </div>
      </template>
      <el-empty v-if="!data?.active_list?.length" :description="T('NoActiveConnections')" :image-size="48" />
      <el-table v-else :data="data.active_list" size="small" stripe>
        <el-table-column :label="T('Source')" min-width="180">
          <template #default="{ row }">
            <div class="conn-peer">
              <span class="conn-name">
                {{ formatConnSource(row).title }}
                <el-tag v-if="row.from_inferred" size="small" type="info" style="margin-left:4px;">~IP</el-tag>
              </span>
              <span v-if="formatConnSource(row).sub" class="conn-sub">{{ formatConnSource(row).sub }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column :label="T('Target')" min-width="170">
          <template #default="{ row }">
            <div class="conn-peer">
              <span class="conn-name">{{ formatConnTarget(row).title }}</span>
              <span class="conn-sub">{{ formatConnTarget(row).sub }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="ip" label="IP" min-width="120" />
        <el-table-column :label="T('StartedAt')" min-width="155">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- Recent Connections -->
    <el-card shadow="hover" class="panel-card">
      <template #header>
        <div class="card-header">
          <span class="card-title">{{ T('RecentConnections') }}</span>
          <el-link v-if="isAdmin" type="primary" :underline="false" @click="goTo('/user/auditConn')">{{ T('ViewAll') }}</el-link>
        </div>
      </template>
      <el-empty v-if="!data?.recent_list?.length" :description="T('NoData')" :image-size="48" />
      <el-table v-else :data="data.recent_list" size="small" stripe>
        <el-table-column :label="T('Source')" min-width="180">
          <template #default="{ row }">
            <div class="conn-peer">
              <span class="conn-name">
                {{ formatConnSource(row).title }}
                <el-tag v-if="row.from_inferred" size="small" type="info" style="margin-left:4px;">~IP</el-tag>
              </span>
              <span v-if="formatConnSource(row).sub" class="conn-sub">{{ formatConnSource(row).sub }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column :label="T('Target')" min-width="170">
          <template #default="{ row }">
            <div class="conn-peer">
              <span class="conn-name">{{ formatConnTarget(row).title }}</span>
              <span class="conn-sub">{{ formatConnTarget(row).sub }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="action" :label="T('Status')" width="100">
          <template #default="{ row }">
            <el-tag :type="row.close_time === 0 && row.action === 'new' ? 'success' : 'info'" size="small">
              {{ row.close_time === 0 && row.action === 'new' ? 'active' : row.action }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="T('Time')" min-width="155">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import { Refresh, Monitor, Connection, Clock, User, Notebook } from '@element-plus/icons-vue';
import { dashboard } from '@/api/rustdesk';
import { useUserStore } from '@/store/user';
import { T } from '@/utils/i18n';
import { liveOnlineCount } from '@/utils/sse';
import Sparkline from '@/components/Sparkline.vue';

const router = useRouter();
const userStore = useUserStore();

const data = ref(null);
const loading = ref(false);
const refreshMs = ref(60000);
let timer = null;

const displayName = computed(() => userStore.nickname || userStore.username || 'User');
const isAdmin = computed(() => data.value?.is_admin || userStore.route_names?.includes('*'));
const displayOnline = computed(() =>
  liveOnlineCount.value !== null ? liveOnlineCount.value : (data.value?.devices_online ?? 0),
);
const connSeries = computed(() => (data.value?.series?.connections || []).map((p) => p.v));
const loginSeries = computed(() => (data.value?.series?.logins || []).map((p) => p.v));

async function fetchDashboard() {
  loading.value = true;
  try {
    const res = await dashboard();
    if (!res.code) {
      data.value = res.data;
    }
  } finally {
    loading.value = false;
  }
}

function resetTimer() {
  if (timer) {
    clearInterval(timer);
    timer = null;
  }
  if (refreshMs.value > 0) {
    timer = setInterval(fetchDashboard, refreshMs.value);
  }
}

function goTo(path) {
  router.push(path);
}

function formatTime(val) {
  if (!val) return '—';
  const d = new Date(val);
  return Number.isNaN(d.getTime()) ? String(val) : d.toLocaleString();
}

function formatConnSource(row) {
  const host = row.from_hostname || row.from_name;
  const user = row.from_username;
  const id = row.from_peer || row.from_inferred_peer_id;
  if (host) {
    const title = user ? `${host} (${user})` : host;
    const sub = id ? `ID: ${id}` : '';
    return { title, sub };
  }
  if (id) {
    return { title: id, sub: user || '' };
  }
  return { title: row.ip || '—', sub: '' };
}

function formatConnTarget(row) {
  const host = row.peer_hostname;
  const user = row.peer_username;
  if (host) {
    const title = user ? `${host} (${user})` : host;
    return { title, sub: `ID: ${row.peer_id}` };
  }
  return { title: row.peer_id || '—', sub: user || '' };
}

onMounted(() => {
  fetchDashboard();
  resetTimer();
});

onUnmounted(() => {
  if (timer) clearInterval(timer);
});
</script>

<style scoped lang="scss">
.dashboard {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.dash-header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
}

.dash-title {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
}

.dash-subtitle {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.dash-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;

  @media (max-width: 1100px) {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  @media (max-width: 600px) {
    grid-template-columns: 1fr;
  }
}

.kpi-card {
  border-radius: 10px;
  :deep(.el-card__body) {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 16px;
    height: 100%;
    box-sizing: border-box;
  }
  &.clickable {
    cursor: pointer;
    transition: border-color 0.2s;
    &:hover {
      border-color: var(--el-color-primary);
    }
  }
}

.kpi-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.kpi-icon {
  font-size: 16px;
}

.kpi-value {
  font-size: 26px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  line-height: 1.2;
}

.online-num {
  color: #10b981;
}

.total-num {
  font-size: 16px;
  font-weight: 400;
  color: var(--el-text-color-secondary);
}

.kpi-sub {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.kpi-spark {
  margin-top: auto;
  padding-top: 6px;
}

.mid-grid {
  display: grid;
  grid-template-columns: 1fr 1.5fr;
  gap: 12px;

  @media (max-width: 960px) {
    grid-template-columns: 1fr;
  }
}

.full-span {
  grid-column: 1 / -1;
}

.panel-card {
  border-radius: 10px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-title {
  font-weight: 600;
  font-size: 15px;
}

.health-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.health-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  &:last-child {
    padding-bottom: 0;
    border-bottom: none;
  }
}

.health-name {
  font-size: 14px;
  font-weight: 600;
}

.health-meta {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.quick-links {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.version-bar {
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid var(--el-border-color-lighter);
  font-size: 12px;
  color: var(--el-text-color-secondary);
  display: flex;
  gap: 8px;
}

.conn-peer {
  display: flex;
  flex-direction: column;
  gap: 2px;
  line-height: 1.3;
}

.conn-name {
  font-weight: 500;
  display: inline-flex;
  align-items: center;
}

.conn-sub {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
</style>
