const tls = require('tls');

if (process.env.NODE_TLS_REJECT_UNAUTHORIZED === '0') {
  const originalConnect = tls.connect;
  tls.connect = function (options, connectionListener) {
    if (options) {
      options.rejectUnauthorized = false;
    }
    return originalConnect.call(this, options, connectionListener);
  };

  tls.checkServerIdentity = () => undefined;
}
