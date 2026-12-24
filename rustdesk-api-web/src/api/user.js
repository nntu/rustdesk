import request from '@/utils/request';

export function login(data) {
  return request({
    url: '/login',
    method: 'post',
    data,
  });
}

export function current() {
  return request({
    url: '/user/current',
    method: 'get',
  });
}

export function list(params) {
  return request({
    url: '/user/list',
    params,
  });
}

export function detail(id) {
  return request({
    url: `/user/detail/${id}`,
  });
}

export function create(data) {
  return request({
    url: '/user/create',
    method: 'post',
    data,
  });
}

export function update(data) {
  return request({
    url: '/user/update',
    method: 'post',
    data,
  });
}

export function remove(data) {
  return request({
    url: '/user/delete',
    method: 'post',
    data,
  });
}

export function changePwd(data) {
  return request({
    url: '/user/changePwd',
    method: 'post',
    data,
  });
}

export function changeCurPwd(data) {
  return request({
    url: '/user/changeCurPwd',
    method: 'post',
    data,
  });
}

export function myOauth() {
  return request({
    url: '/user/myOauth',
    method: 'post',
  });
}

export function groupUsers(data) {
  return request({
    url: '/user/groupUsers',
    method: 'post',
    data,
  });
}

export function register(data) {
  return request({
    url: '/user/register',
    method: 'post',
    data,
  });
}

export function totpSetup() {
  return request({
    url: '/user/totp/setup',
    method: 'post',
  });
}

export function totpEnable(data) {
  return request({
    url: '/user/totp/enable',
    method: 'post',
    data,
  });
}

export function totpDisable(data) {
  return request({
    url: '/user/totp/disable',
    method: 'post',
    data,
  });
}
