// 测试token存储和获取
console.log('=== Token测试 ===');

// 检查localStorage中的token
const tokenFromStorage = localStorage.getItem('authToken');
console.log('localStorage.authToken:', tokenFromStorage);

// 检查cookie中的token
const cookieToken = getCookie('token');
console.log('cookie.token:', cookieToken);

// 检查当前页面URL参数
const urlParams = new URLSearchParams(window.location.search);
console.log('URL参数:', Object.fromEntries(urlParams));

// 测试登录流程
console.log('\n=== 模拟登录流程 ===');
const testUsername = 'testuser';
const testPassword = '123456';

console.log('测试用户名:', testUsername);
console.log('测试密码长度:', testPassword.length);

// 检查登录函数是否存在
console.log('login函数:', typeof window.login);

// 如果有登录函数，模拟调用
if (typeof window.login === 'function') {
    console.log('✓ login函数可用');
} else {
    console.log('✗ login函数不可用');
}

// 检查关键DOM元素
const elements = ['username', 'password', 'loginBtn'];
elements.forEach(id => {
    const el = document.getElementById(id) || document.querySelector(`[onclick="login()"]`);
    console.log(`${id}: ${el ? '✓ 存在' : '✗ 不存在'}`);
});

console.log('\n=== 测试完成 ===');