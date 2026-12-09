function JS(a, o) {
  for (var r = 0; r < o.length; r++) {
    const c = o[r];
    if (typeof c != "string" && !Array.isArray(c)) {
      for (const s in c)
        if (s !== "default" && !(s in a)) {
          const d = Object.getOwnPropertyDescriptor(c, s);
          d && Object.defineProperty(a, s, d.get ? d : {
            enumerable: !0,
            get: () => c[s]
          });
        }
    }
  }
  return Object.freeze(Object.defineProperty(a, Symbol.toStringTag, { value: "Module" }));
}
function PS(a) {
  return a && a.__esModule && Object.prototype.hasOwnProperty.call(a, "default") ? a.default : a;
}
var xs = { exports: {} }, Gu = {};
/**
 * @license React
 * react-jsx-runtime.production.js
 *
 * Copyright (c) Meta Platforms, Inc. and affiliates.
 *
 * This source code is licensed under the MIT license found in the
 * LICENSE file in the root directory of this source tree.
 */
var tv;
function kS() {
  if (tv) return Gu;
  tv = 1;
  var a = Symbol.for("react.transitional.element"), o = Symbol.for("react.fragment");
  function r(c, s, d) {
    var m = null;
    if (d !== void 0 && (m = "" + d), s.key !== void 0 && (m = "" + s.key), "key" in s) {
      d = {};
      for (var p in s)
        p !== "key" && (d[p] = s[p]);
    } else d = s;
    return s = d.ref, {
      $$typeof: a,
      type: c,
      key: m,
      ref: s !== void 0 ? s : null,
      props: d
    };
  }
  return Gu.Fragment = o, Gu.jsx = r, Gu.jsxs = r, Gu;
}
var nv;
function WS() {
  return nv || (nv = 1, xs.exports = kS()), xs.exports;
}
var E = WS(), Rs = { exports: {} }, qu = {}, Ts = { exports: {} }, Ds = {};
/**
 * @license React
 * scheduler.production.js
 *
 * Copyright (c) Meta Platforms, Inc. and affiliates.
 *
 * This source code is licensed under the MIT license found in the
 * LICENSE file in the root directory of this source tree.
 */
var lv;
function e1() {
  return lv || (lv = 1, (function(a) {
    function o(Z, le) {
      var ae = Z.length;
      Z.push(le);
      e: for (; 0 < ae; ) {
        var Me = ae - 1 >>> 1, Re = Z[Me];
        if (0 < s(Re, le))
          Z[Me] = le, Z[ae] = Re, ae = Me;
        else break e;
      }
    }
    function r(Z) {
      return Z.length === 0 ? null : Z[0];
    }
    function c(Z) {
      if (Z.length === 0) return null;
      var le = Z[0], ae = Z.pop();
      if (ae !== le) {
        Z[0] = ae;
        e: for (var Me = 0, Re = Z.length, Xt = Re >>> 1; Me < Xt; ) {
          var Sn = 2 * (Me + 1) - 1, _l = Z[Sn], x = Sn + 1, G = Z[x];
          if (0 > s(_l, ae))
            x < Re && 0 > s(G, _l) ? (Z[Me] = G, Z[x] = ae, Me = x) : (Z[Me] = _l, Z[Sn] = ae, Me = Sn);
          else if (x < Re && 0 > s(G, ae))
            Z[Me] = G, Z[x] = ae, Me = x;
          else break e;
        }
      }
      return le;
    }
    function s(Z, le) {
      var ae = Z.sortIndex - le.sortIndex;
      return ae !== 0 ? ae : Z.id - le.id;
    }
    if (a.unstable_now = void 0, typeof performance == "object" && typeof performance.now == "function") {
      var d = performance;
      a.unstable_now = function() {
        return d.now();
      };
    } else {
      var m = Date, p = m.now();
      a.unstable_now = function() {
        return m.now() - p;
      };
    }
    var v = [], S = [], b = 1, h = null, _ = 3, O = !1, N = !1, j = !1, L = !1, B = typeof setTimeout == "function" ? setTimeout : null, $ = typeof clearTimeout == "function" ? clearTimeout : null, Q = typeof setImmediate < "u" ? setImmediate : null;
    function te(Z) {
      for (var le = r(S); le !== null; ) {
        if (le.callback === null) c(S);
        else if (le.startTime <= Z)
          c(S), le.sortIndex = le.expirationTime, o(v, le);
        else break;
        le = r(S);
      }
    }
    function V(Z) {
      if (j = !1, te(Z), !N)
        if (r(v) !== null)
          N = !0, X || (X = !0, se());
        else {
          var le = r(S);
          le !== null && qe(V, le.startTime - Z);
        }
    }
    var X = !1, q = -1, F = 5, P = -1;
    function ce() {
      return L ? !0 : !(a.unstable_now() - P < F);
    }
    function _e() {
      if (L = !1, X) {
        var Z = a.unstable_now();
        P = Z;
        var le = !0;
        try {
          e: {
            N = !1, j && (j = !1, $(q), q = -1), O = !0;
            var ae = _;
            try {
              t: {
                for (te(Z), h = r(v); h !== null && !(h.expirationTime > Z && ce()); ) {
                  var Me = h.callback;
                  if (typeof Me == "function") {
                    h.callback = null, _ = h.priorityLevel;
                    var Re = Me(
                      h.expirationTime <= Z
                    );
                    if (Z = a.unstable_now(), typeof Re == "function") {
                      h.callback = Re, te(Z), le = !0;
                      break t;
                    }
                    h === r(v) && c(v), te(Z);
                  } else c(v);
                  h = r(v);
                }
                if (h !== null) le = !0;
                else {
                  var Xt = r(S);
                  Xt !== null && qe(
                    V,
                    Xt.startTime - Z
                  ), le = !1;
                }
              }
              break e;
            } finally {
              h = null, _ = ae, O = !1;
            }
            le = void 0;
          }
        } finally {
          le ? se() : X = !1;
        }
      }
    }
    var se;
    if (typeof Q == "function")
      se = function() {
        Q(_e);
      };
    else if (typeof MessageChannel < "u") {
      var At = new MessageChannel(), Wt = At.port2;
      At.port1.onmessage = _e, se = function() {
        Wt.postMessage(null);
      };
    } else
      se = function() {
        B(_e, 0);
      };
    function qe(Z, le) {
      q = B(function() {
        Z(a.unstable_now());
      }, le);
    }
    a.unstable_IdlePriority = 5, a.unstable_ImmediatePriority = 1, a.unstable_LowPriority = 4, a.unstable_NormalPriority = 3, a.unstable_Profiling = null, a.unstable_UserBlockingPriority = 2, a.unstable_cancelCallback = function(Z) {
      Z.callback = null;
    }, a.unstable_forceFrameRate = function(Z) {
      0 > Z || 125 < Z ? console.error(
        "forceFrameRate takes a positive int between 0 and 125, forcing frame rates higher than 125 fps is not supported"
      ) : F = 0 < Z ? Math.floor(1e3 / Z) : 5;
    }, a.unstable_getCurrentPriorityLevel = function() {
      return _;
    }, a.unstable_next = function(Z) {
      switch (_) {
        case 1:
        case 2:
        case 3:
          var le = 3;
          break;
        default:
          le = _;
      }
      var ae = _;
      _ = le;
      try {
        return Z();
      } finally {
        _ = ae;
      }
    }, a.unstable_requestPaint = function() {
      L = !0;
    }, a.unstable_runWithPriority = function(Z, le) {
      switch (Z) {
        case 1:
        case 2:
        case 3:
        case 4:
        case 5:
          break;
        default:
          Z = 3;
      }
      var ae = _;
      _ = Z;
      try {
        return le();
      } finally {
        _ = ae;
      }
    }, a.unstable_scheduleCallback = function(Z, le, ae) {
      var Me = a.unstable_now();
      switch (typeof ae == "object" && ae !== null ? (ae = ae.delay, ae = typeof ae == "number" && 0 < ae ? Me + ae : Me) : ae = Me, Z) {
        case 1:
          var Re = -1;
          break;
        case 2:
          Re = 250;
          break;
        case 5:
          Re = 1073741823;
          break;
        case 4:
          Re = 1e4;
          break;
        default:
          Re = 5e3;
      }
      return Re = ae + Re, Z = {
        id: b++,
        callback: le,
        priorityLevel: Z,
        startTime: ae,
        expirationTime: Re,
        sortIndex: -1
      }, ae > Me ? (Z.sortIndex = ae, o(S, Z), r(v) === null && Z === r(S) && (j ? ($(q), q = -1) : j = !0, qe(V, ae - Me))) : (Z.sortIndex = Re, o(v, Z), N || O || (N = !0, X || (X = !0, se()))), Z;
    }, a.unstable_shouldYield = ce, a.unstable_wrapCallback = function(Z) {
      var le = _;
      return function() {
        var ae = _;
        _ = le;
        try {
          return Z.apply(this, arguments);
        } finally {
          _ = ae;
        }
      };
    };
  })(Ds)), Ds;
}
var av;
function t1() {
  return av || (av = 1, Ts.exports = e1()), Ts.exports;
}
var Os = { exports: {} }, re = {};
/**
 * @license React
 * react.production.js
 *
 * Copyright (c) Meta Platforms, Inc. and affiliates.
 *
 * This source code is licensed under the MIT license found in the
 * LICENSE file in the root directory of this source tree.
 */
var uv;
function n1() {
  if (uv) return re;
  uv = 1;
  var a = Symbol.for("react.transitional.element"), o = Symbol.for("react.portal"), r = Symbol.for("react.fragment"), c = Symbol.for("react.strict_mode"), s = Symbol.for("react.profiler"), d = Symbol.for("react.consumer"), m = Symbol.for("react.context"), p = Symbol.for("react.forward_ref"), v = Symbol.for("react.suspense"), S = Symbol.for("react.memo"), b = Symbol.for("react.lazy"), h = Symbol.for("react.activity"), _ = Symbol.for("react.view_transition"), O = Symbol.iterator;
  function N(x) {
    return x === null || typeof x != "object" ? null : (x = O && x[O] || x["@@iterator"], typeof x == "function" ? x : null);
  }
  var j = {
    isMounted: function() {
      return !1;
    },
    enqueueForceUpdate: function() {
    },
    enqueueReplaceState: function() {
    },
    enqueueSetState: function() {
    }
  }, L = Object.assign, B = {};
  function $(x, G, W) {
    this.props = x, this.context = G, this.refs = B, this.updater = W || j;
  }
  $.prototype.isReactComponent = {}, $.prototype.setState = function(x, G) {
    if (typeof x != "object" && typeof x != "function" && x != null)
      throw Error(
        "takes an object of state variables to update or a function which returns an object of state variables."
      );
    this.updater.enqueueSetState(this, x, G, "setState");
  }, $.prototype.forceUpdate = function(x) {
    this.updater.enqueueForceUpdate(this, x, "forceUpdate");
  };
  function Q() {
  }
  Q.prototype = $.prototype;
  function te(x, G, W) {
    this.props = x, this.context = G, this.refs = B, this.updater = W || j;
  }
  var V = te.prototype = new Q();
  V.constructor = te, L(V, $.prototype), V.isPureReactComponent = !0;
  var X = Array.isArray;
  function q() {
  }
  var F = { H: null, A: null, T: null, S: null }, P = Object.prototype.hasOwnProperty;
  function ce(x, G, W) {
    var ee = W.ref;
    return {
      $$typeof: a,
      type: x,
      key: G,
      ref: ee !== void 0 ? ee : null,
      props: W
    };
  }
  function _e(x, G) {
    return ce(x.type, G, x.props);
  }
  function se(x) {
    return typeof x == "object" && x !== null && x.$$typeof === a;
  }
  function At(x) {
    var G = { "=": "=0", ":": "=2" };
    return "$" + x.replace(/[=:]/g, function(W) {
      return G[W];
    });
  }
  var Wt = /\/+/g;
  function qe(x, G) {
    return typeof x == "object" && x !== null && x.key != null ? At("" + x.key) : G.toString(36);
  }
  function Z(x) {
    switch (x.status) {
      case "fulfilled":
        return x.value;
      case "rejected":
        throw x.reason;
      default:
        switch (typeof x.status == "string" ? x.then(q, q) : (x.status = "pending", x.then(
          function(G) {
            x.status === "pending" && (x.status = "fulfilled", x.value = G);
          },
          function(G) {
            x.status === "pending" && (x.status = "rejected", x.reason = G);
          }
        )), x.status) {
          case "fulfilled":
            return x.value;
          case "rejected":
            throw x.reason;
        }
    }
    throw x;
  }
  function le(x, G, W, ee, Se) {
    var be = typeof x;
    (be === "undefined" || be === "boolean") && (x = null);
    var Ee = !1;
    if (x === null) Ee = !0;
    else
      switch (be) {
        case "bigint":
        case "string":
        case "number":
          Ee = !0;
          break;
        case "object":
          switch (x.$$typeof) {
            case a:
            case o:
              Ee = !0;
              break;
            case b:
              return Ee = x._init, le(
                Ee(x._payload),
                G,
                W,
                ee,
                Se
              );
          }
      }
    if (Ee)
      return Se = Se(x), Ee = ee === "" ? "." + qe(x, 0) : ee, X(Se) ? (W = "", Ee != null && (W = Ee.replace(Wt, "$&/") + "/"), le(Se, G, W, "", function(_n) {
        return _n;
      })) : Se != null && (se(Se) && (Se = _e(
        Se,
        W + (Se.key == null || x && x.key === Se.key ? "" : ("" + Se.key).replace(
          Wt,
          "$&/"
        ) + "/") + Ee
      )), G.push(Se)), 1;
    Ee = 0;
    var J = ee === "" ? "." : ee + ":";
    if (X(x))
      for (var oe = 0; oe < x.length; oe++)
        ee = x[oe], be = J + qe(ee, oe), Ee += le(
          ee,
          G,
          W,
          be,
          Se
        );
    else if (oe = N(x), typeof oe == "function")
      for (x = oe.call(x), oe = 0; !(ee = x.next()).done; )
        ee = ee.value, be = J + qe(ee, oe++), Ee += le(
          ee,
          G,
          W,
          be,
          Se
        );
    else if (be === "object") {
      if (typeof x.then == "function")
        return le(
          Z(x),
          G,
          W,
          ee,
          Se
        );
      throw G = String(x), Error(
        "Objects are not valid as a React child (found: " + (G === "[object Object]" ? "object with keys {" + Object.keys(x).join(", ") + "}" : G) + "). If you meant to render a collection of children, use an array instead."
      );
    }
    return Ee;
  }
  function ae(x, G, W) {
    if (x == null) return x;
    var ee = [], Se = 0;
    return le(x, ee, "", "", function(be) {
      return G.call(W, be, Se++);
    }), ee;
  }
  function Me(x) {
    if (x._status === -1) {
      var G = x._result, W = G();
      W.then(
        function(ee) {
          (x._status === 0 || x._status === -1) && (x._status = 1, x._result = ee, W.status === void 0 && (W.status = "fulfilled", W.value = ee));
        },
        function(ee) {
          (x._status === 0 || x._status === -1) && (x._status = 2, x._result = ee, W.status === void 0 && (W.status = "rejected", W.reason = ee));
        }
      ), x._status === -1 && (x._status = 0, x._result = W);
    }
    if (x._status === 1) return x._result.default;
    throw x._result;
  }
  var Re = typeof reportError == "function" ? reportError : function(x) {
    if (typeof window == "object" && typeof window.ErrorEvent == "function") {
      var G = new window.ErrorEvent("error", {
        bubbles: !0,
        cancelable: !0,
        message: typeof x == "object" && x !== null && typeof x.message == "string" ? String(x.message) : String(x),
        error: x
      });
      if (!window.dispatchEvent(G)) return;
    } else if (typeof process == "object" && typeof process.emit == "function") {
      process.emit("uncaughtException", x);
      return;
    }
    console.error(x);
  };
  function Xt(x) {
    var G = F.T, W = {};
    W.types = G !== null ? G.types : null, F.T = W;
    try {
      var ee = x(), Se = F.S;
      Se !== null && Se(W, ee), typeof ee == "object" && ee !== null && typeof ee.then == "function" && ee.then(q, Re);
    } catch (be) {
      Re(be);
    } finally {
      G !== null && W.types !== null && (G.types = W.types), F.T = G;
    }
  }
  function Sn(x) {
    var G = F.T;
    if (G !== null) {
      var W = G.types;
      W === null ? G.types = [x] : W.indexOf(x) === -1 && W.push(x);
    } else Xt(Sn.bind(null, x));
  }
  var _l = {
    map: ae,
    forEach: function(x, G, W) {
      ae(
        x,
        function() {
          G.apply(this, arguments);
        },
        W
      );
    },
    count: function(x) {
      var G = 0;
      return ae(x, function() {
        G++;
      }), G;
    },
    toArray: function(x) {
      return ae(x, function(G) {
        return G;
      }) || [];
    },
    only: function(x) {
      if (!se(x))
        throw Error(
          "React.Children.only expected to receive a single React element child."
        );
      return x;
    }
  };
  return re.Activity = h, re.Children = _l, re.Component = $, re.Fragment = r, re.Profiler = s, re.PureComponent = te, re.StrictMode = c, re.Suspense = v, re.ViewTransition = _, re.__CLIENT_INTERNALS_DO_NOT_USE_OR_WARN_USERS_THEY_CANNOT_UPGRADE = F, re.__COMPILER_RUNTIME = {
    __proto__: null,
    c: function(x) {
      return F.H.useMemoCache(x);
    }
  }, re.addTransitionType = Sn, re.cache = function(x) {
    return function() {
      return x.apply(null, arguments);
    };
  }, re.cacheSignal = function() {
    return null;
  }, re.cloneElement = function(x, G, W) {
    if (x == null)
      throw Error(
        "The argument must be a React element, but you passed " + x + "."
      );
    var ee = L({}, x.props), Se = x.key;
    if (G != null)
      for (be in G.key !== void 0 && (Se = "" + G.key), G)
        !P.call(G, be) || be === "key" || be === "__self" || be === "__source" || be === "ref" && G.ref === void 0 || (ee[be] = G[be]);
    var be = arguments.length - 2;
    if (be === 1) ee.children = W;
    else if (1 < be) {
      for (var Ee = Array(be), J = 0; J < be; J++)
        Ee[J] = arguments[J + 2];
      ee.children = Ee;
    }
    return ce(x.type, Se, ee);
  }, re.createContext = function(x) {
    return x = {
      $$typeof: m,
      _currentValue: x,
      _currentValue2: x,
      _threadCount: 0,
      Provider: null,
      Consumer: null
    }, x.Provider = x, x.Consumer = {
      $$typeof: d,
      _context: x
    }, x;
  }, re.createElement = function(x, G, W) {
    var ee, Se = {}, be = null;
    if (G != null)
      for (ee in G.key !== void 0 && (be = "" + G.key), G)
        P.call(G, ee) && ee !== "key" && ee !== "__self" && ee !== "__source" && (Se[ee] = G[ee]);
    var Ee = arguments.length - 2;
    if (Ee === 1) Se.children = W;
    else if (1 < Ee) {
      for (var J = Array(Ee), oe = 0; oe < Ee; oe++)
        J[oe] = arguments[oe + 2];
      Se.children = J;
    }
    if (x && x.defaultProps)
      for (ee in Ee = x.defaultProps, Ee)
        Se[ee] === void 0 && (Se[ee] = Ee[ee]);
    return ce(x, be, Se);
  }, re.createRef = function() {
    return { current: null };
  }, re.forwardRef = function(x) {
    return { $$typeof: p, render: x };
  }, re.isValidElement = se, re.lazy = function(x) {
    return {
      $$typeof: b,
      _payload: { _status: -1, _result: x },
      _init: Me
    };
  }, re.memo = function(x, G) {
    return {
      $$typeof: S,
      type: x,
      compare: G === void 0 ? null : G
    };
  }, re.startTransition = Xt, re.unstable_useCacheRefresh = function() {
    return F.H.useCacheRefresh();
  }, re.use = function(x) {
    return F.H.use(x);
  }, re.useActionState = function(x, G, W) {
    return F.H.useActionState(x, G, W);
  }, re.useCallback = function(x, G) {
    return F.H.useCallback(x, G);
  }, re.useContext = function(x) {
    return F.H.useContext(x);
  }, re.useDebugValue = function() {
  }, re.useDeferredValue = function(x, G) {
    return F.H.useDeferredValue(x, G);
  }, re.useEffect = function(x, G) {
    return F.H.useEffect(x, G);
  }, re.useEffectEvent = function(x) {
    return F.H.useEffectEvent(x);
  }, re.useId = function() {
    return F.H.useId();
  }, re.useImperativeHandle = function(x, G, W) {
    return F.H.useImperativeHandle(x, G, W);
  }, re.useInsertionEffect = function(x, G) {
    return F.H.useInsertionEffect(x, G);
  }, re.useLayoutEffect = function(x, G) {
    return F.H.useLayoutEffect(x, G);
  }, re.useMemo = function(x, G) {
    return F.H.useMemo(x, G);
  }, re.useOptimistic = function(x, G) {
    return F.H.useOptimistic(x, G);
  }, re.useReducer = function(x, G, W) {
    return F.H.useReducer(x, G, W);
  }, re.useRef = function(x) {
    return F.H.useRef(x);
  }, re.useState = function(x) {
    return F.H.useState(x);
  }, re.useSyncExternalStore = function(x, G, W) {
    return F.H.useSyncExternalStore(
      x,
      G,
      W
    );
  }, re.useTransition = function() {
    return F.H.useTransition();
  }, re.version = "19.3.1", re;
}
var iv;
function gf() {
  return iv || (iv = 1, Os.exports = n1()), Os.exports;
}
var ws = { exports: {} }, it = {};
/**
 * @license React
 * react-dom.production.js
 *
 * Copyright (c) Meta Platforms, Inc. and affiliates.
 *
 * This source code is licensed under the MIT license found in the
 * LICENSE file in the root directory of this source tree.
 */
var ov;
function l1() {
  if (ov) return it;
  ov = 1;
  var a = gf();
  function o(b) {
    var h = "https://react.dev/errors/" + b;
    if (1 < arguments.length) {
      h += "?args[]=" + encodeURIComponent(arguments[1]);
      for (var _ = 2; _ < arguments.length; _++)
        h += "&args[]=" + encodeURIComponent(arguments[_]);
    }
    return "Minified React error #" + b + "; visit " + h + " for the full message or use the non-minified dev environment for full errors and additional helpful warnings.";
  }
  function r() {
  }
  var c = {
    d: {
      f: r,
      r: function() {
        throw Error(o(522));
      },
      D: r,
      C: r,
      L: r,
      m: r,
      X: r,
      S: r,
      M: r
    },
    p: 0,
    findDOMNode: null
  }, s = Symbol.for("react.portal"), d = Symbol.for("react.recoverable"), m = Symbol.for("react.optimistic_key");
  function p(b, h, _) {
    var O = 3 < arguments.length && arguments[3] !== void 0 ? arguments[3] : null;
    return {
      $$typeof: s,
      key: O == null ? null : O === m ? m : "" + O,
      children: b,
      containerInfo: h,
      implementation: _
    };
  }
  var v = a.__CLIENT_INTERNALS_DO_NOT_USE_OR_WARN_USERS_THEY_CANNOT_UPGRADE;
  function S(b, h) {
    if (b === "font") return "";
    if (typeof h == "string")
      return h === "use-credentials" ? h : "";
  }
  return it.__DOM_INTERNALS_DO_NOT_USE_OR_WARN_USERS_THEY_CANNOT_UPGRADE = c, it.browser = function(b) {
    return { $$typeof: d, _reason: b };
  }, it.createPortal = function(b, h) {
    var _ = 2 < arguments.length && arguments[2] !== void 0 ? arguments[2] : null;
    if (!h || h.nodeType !== 1 && h.nodeType !== 9 && h.nodeType !== 11)
      throw Error(o(299));
    return p(b, h, null, _);
  }, it.flushSync = function(b) {
    var h = v.T, _ = c.p;
    try {
      if (v.T = null, c.p = 2, b) return b();
    } finally {
      v.T = h, c.p = _, c.d.f();
    }
  }, it.preconnect = function(b, h) {
    typeof b == "string" && (h ? (h = h.crossOrigin, h = typeof h == "string" ? h === "use-credentials" ? h : "" : void 0) : h = null, c.d.C(b, h));
  }, it.prefetchDNS = function(b) {
    typeof b == "string" && c.d.D(b);
  }, it.preinit = function(b, h) {
    if (typeof b == "string" && h && typeof h.as == "string") {
      var _ = h.as, O = S(_, h.crossOrigin), N = typeof h.integrity == "string" ? h.integrity : void 0, j = typeof h.fetchPriority == "string" ? h.fetchPriority : void 0;
      _ === "style" ? c.d.S(
        b,
        typeof h.precedence == "string" ? h.precedence : void 0,
        {
          crossOrigin: O,
          integrity: N,
          fetchPriority: j
        }
      ) : _ === "script" && c.d.X(b, {
        crossOrigin: O,
        integrity: N,
        fetchPriority: j,
        nonce: typeof h.nonce == "string" ? h.nonce : void 0
      });
    }
  }, it.preinitModule = function(b, h) {
    if (typeof b == "string")
      if (typeof h == "object" && h !== null) {
        if (h.as == null || h.as === "script") {
          var _ = S(
            h.as,
            h.crossOrigin
          );
          c.d.M(b, {
            crossOrigin: _,
            integrity: typeof h.integrity == "string" ? h.integrity : void 0,
            nonce: typeof h.nonce == "string" ? h.nonce : void 0,
            fetchPriority: typeof h.fetchPriority == "string" ? h.fetchPriority : void 0
          });
        }
      } else h == null && c.d.M(b);
  }, it.preload = function(b, h) {
    if (typeof b == "string" && typeof h == "object" && h !== null && typeof h.as == "string") {
      var _ = h.as, O = S(_, h.crossOrigin);
      c.d.L(b, _, {
        crossOrigin: O,
        integrity: typeof h.integrity == "string" ? h.integrity : void 0,
        nonce: typeof h.nonce == "string" ? h.nonce : void 0,
        type: typeof h.type == "string" ? h.type : void 0,
        fetchPriority: typeof h.fetchPriority == "string" ? h.fetchPriority : void 0,
        referrerPolicy: typeof h.referrerPolicy == "string" ? h.referrerPolicy : void 0,
        imageSrcSet: typeof h.imageSrcSet == "string" ? h.imageSrcSet : void 0,
        imageSizes: typeof h.imageSizes == "string" ? h.imageSizes : void 0,
        media: typeof h.media == "string" ? h.media : void 0
      });
    }
  }, it.preloadModule = function(b, h) {
    if (typeof b == "string")
      if (h) {
        var _ = S(h.as, h.crossOrigin);
        c.d.m(b, {
          as: typeof h.as == "string" && h.as !== "script" ? h.as : void 0,
          crossOrigin: _,
          integrity: typeof h.integrity == "string" ? h.integrity : void 0,
          nonce: typeof h.nonce == "string" ? h.nonce : void 0,
          fetchPriority: typeof h.fetchPriority == "string" ? h.fetchPriority : void 0
        });
      } else c.d.m(b);
  }, it.requestFormReset = function(b) {
    c.d.r(b);
  }, it.unstable_batchedUpdates = function(b, h) {
    return b(h);
  }, it.useFormState = function(b, h, _) {
    return v.H.useFormState(b, h, _);
  }, it.useFormStatus = function() {
    return v.H.useHostTransitionStatus();
  }, it.version = "19.3.1", it;
}
var rv;
function Uv() {
  if (rv) return ws.exports;
  rv = 1;
  function a() {
    if (!(typeof __REACT_DEVTOOLS_GLOBAL_HOOK__ > "u" || typeof __REACT_DEVTOOLS_GLOBAL_HOOK__.checkDCE != "function"))
      try {
        __REACT_DEVTOOLS_GLOBAL_HOOK__.checkDCE(a);
      } catch (o) {
        console.error(o);
      }
  }
  return a(), ws.exports = l1(), ws.exports;
}
/**
 * @license React
 * react-dom-client.production.js
 *
 * Copyright (c) Meta Platforms, Inc. and affiliates.
 *
 * This source code is licensed under the MIT license found in the
 * LICENSE file in the root directory of this source tree.
 */
var cv;
function a1() {
  if (cv) return qu;
  cv = 1;
  var a = t1(), o = gf(), r = Uv();
  function c(e) {
    var t = "https://react.dev/errors/" + e;
    if (1 < arguments.length) {
      t += "?args[]=" + encodeURIComponent(arguments[1]);
      for (var n = 2; n < arguments.length; n++)
        t += "&args[]=" + encodeURIComponent(arguments[n]);
    }
    return "Minified React error #" + e + "; visit " + t + " for the full message or use the non-minified dev environment for full errors and additional helpful warnings.";
  }
  function s(e) {
    return !(!e || e.nodeType !== 1 && e.nodeType !== 9 && e.nodeType !== 11);
  }
  function d(e) {
    for (var t = e, n = t; n && !n.alternate; )
      t = n, (t.flags & 4098) !== 0 && (e = t.return), n = t.return;
    for (; t.return; ) t = t.return;
    return t.tag === 3 ? e : null;
  }
  function m(e) {
    if (e.tag === 13) {
      var t = e.memoizedState;
      if (t === null && (e = e.alternate, e !== null && (t = e.memoizedState)), t !== null) return t.dehydrated;
    }
    return null;
  }
  function p(e) {
    if (e.tag === 31) {
      var t = e.memoizedState;
      if (t === null && (e = e.alternate, e !== null && (t = e.memoizedState)), t !== null) return t.dehydrated;
    }
    return null;
  }
  function v(e) {
    if (d(e) !== e)
      throw Error(c(188));
  }
  function S(e) {
    var t = e.alternate;
    if (!t) {
      if (t = d(e), t === null) throw Error(c(188));
      return t !== e ? null : e;
    }
    for (var n = e, l = t; ; ) {
      var u = n.return;
      if (u === null) break;
      var i = u.alternate;
      if (i === null) {
        if (l = u.return, l !== null) {
          n = l;
          continue;
        }
        break;
      }
      if (u.child === i.child) {
        for (i = u.child; i; ) {
          if (i === n) return v(u), e;
          if (i === l) return v(u), t;
          i = i.sibling;
        }
        throw Error(c(188));
      }
      if (n.return !== l.return) n = u, l = i;
      else {
        for (var f = !1, g = u.child; g; ) {
          if (g === n) {
            f = !0, n = u, l = i;
            break;
          }
          if (g === l) {
            f = !0, l = u, n = i;
            break;
          }
          g = g.sibling;
        }
        if (!f) {
          for (g = i.child; g; ) {
            if (g === n) {
              f = !0, n = i, l = u;
              break;
            }
            if (g === l) {
              f = !0, l = i, n = u;
              break;
            }
            g = g.sibling;
          }
          if (!f) throw Error(c(189));
        }
      }
      if (n.alternate !== l) throw Error(c(190));
    }
    if (n.tag !== 3) throw Error(c(188));
    return n.stateNode.current === n ? e : t;
  }
  function b(e) {
    var t = e.tag;
    if (t === 5 || t === 26 || t === 27 || t === 6) return e;
    for (e = e.child; e !== null; ) {
      if (t = b(e), t !== null) return t;
      e = e.sibling;
    }
    return null;
  }
  function h(e, t, n, l, u, i) {
    for (; e !== null; ) {
      if ((e.tag === 5 || e.tag === 27 || e.tag === 6) && n(e, l, u, i) || (e.tag !== 22 || e.memoizedState === null) && (t || e.tag !== 5 && e.tag !== 27) && h(
        e.child,
        t,
        n,
        l,
        u,
        i
      ))
        return !0;
      e = e.sibling;
    }
    return !1;
  }
  function _(e) {
    for (e = e.return; e !== null; ) {
      if (e.tag === 3 || e.tag === 5 || e.tag === 27) return e;
      e = e.return;
    }
    return null;
  }
  function O(e) {
    var t = !1;
    for (e = e.return; e !== null && (e.tag === 4 && (t = !0), !(e.tag === 3 || e.tag === 5 || e.tag === 27)); )
      e = e.return;
    return t;
  }
  function N(e) {
    var t = [null, null], n = _(e);
    return n === null || j(
      t,
      e,
      n.child,
      { foundSelf: !1 }
    ), t;
  }
  function j(e, t, n, l) {
    for (; n !== null; ) {
      if (n === t) l.foundSelf = !0;
      else if (n.tag === 5 || n.tag === 27 || n.tag === 6) {
        if (l.foundSelf) return e[1] = n, !0;
        e[0] = n;
      } else if ((n.tag !== 22 || n.memoizedState === null) && j(
        e,
        t,
        n.child,
        l
      ))
        return !0;
      n = n.sibling;
    }
    return !1;
  }
  function L(e) {
    switch (e.tag) {
      case 5:
      case 27:
      case 6:
        return e.stateNode;
      case 3:
        return e.stateNode.containerInfo;
      default:
        throw Error(c(559));
    }
  }
  var B = null, $ = null;
  function Q(e, t, n) {
    return e === n ? !0 : e === t ? (B = e, !0) : !1;
  }
  function te(e, t, n) {
    return e === n ? ($ = e, !1) : e === t ? ($ !== null && (B = e), !0) : !1;
  }
  function V(e) {
    if (e === null) return null;
    do
      e = e === null ? null : e.return;
    while (e && e.tag !== 5 && e.tag !== 27 && e.tag !== 3);
    return e || null;
  }
  function X(e, t, n) {
    for (var l = 0, u = e; u; u = n(u)) l++;
    u = 0;
    for (var i = t; i; i = n(i)) u++;
    for (; 0 < l - u; ) e = n(e), l--;
    for (; 0 < u - l; ) t = n(t), u--;
    for (; l--; ) {
      if (e === t || t !== null && e === t.alternate)
        return e;
      e = n(e), t = n(t);
    }
    return null;
  }
  var q = Object.assign, F = Symbol.for("react.element"), P = Symbol.for("react.transitional.element"), ce = Symbol.for("react.portal"), _e = Symbol.for("react.fragment"), se = Symbol.for("react.strict_mode"), At = Symbol.for("react.profiler"), Wt = Symbol.for("react.consumer"), qe = Symbol.for("react.context"), Z = Symbol.for("react.forward_ref"), le = Symbol.for("react.suspense"), ae = Symbol.for("react.suspense_list"), Me = Symbol.for("react.memo"), Re = Symbol.for("react.lazy"), Xt = Symbol.for("react.activity"), Sn = Symbol.for("react.legacy_hidden"), _l = Symbol.for("react.memo_cache_sentinel"), x = Symbol.for("react.view_transition"), G = Symbol.for("react.recoverable"), W = Symbol.iterator;
  function ee(e) {
    return e === null || typeof e != "object" ? null : (e = W && e[W] || e["@@iterator"], typeof e == "function" ? e : null);
  }
  var Se = Symbol.for("react.client.reference");
  function be(e) {
    if (e == null) return null;
    if (typeof e == "function")
      return e.$$typeof === Se ? null : e.displayName || e.name || null;
    if (typeof e == "string") return e;
    switch (e) {
      case _e:
        return "Fragment";
      case At:
        return "Profiler";
      case se:
        return "StrictMode";
      case le:
        return "Suspense";
      case ae:
        return "SuspenseList";
      case Xt:
        return "Activity";
      case x:
        return "ViewTransition";
    }
    if (typeof e == "object")
      switch (e.$$typeof) {
        case ce:
          return "Portal";
        case qe:
          return e.displayName || "Context";
        case Wt:
          return (e._context.displayName || "Context") + ".Consumer";
        case Z:
          var t = e.render;
          return e = e.displayName, e || (e = t.displayName || t.name || "", e = e !== "" ? "ForwardRef(" + e + ")" : "ForwardRef"), e;
        case Me:
          return t = e.displayName || null, t !== null ? t : be(e.type) || "Memo";
        case Re:
          t = e._payload, e = e._init;
          try {
            return be(e(t));
          } catch {
          }
      }
    return null;
  }
  var Ee = Array.isArray, J = o.__CLIENT_INTERNALS_DO_NOT_USE_OR_WARN_USERS_THEY_CANNOT_UPGRADE, oe = r.__DOM_INTERNALS_DO_NOT_USE_OR_WARN_USERS_THEY_CANNOT_UPGRADE, _n = {
    pending: !1,
    data: null,
    method: null,
    action: null
  }, Xo = [], Kl = -1;
  function en(e) {
    return { current: e };
  }
  function We(e) {
    0 > Kl || (e.current = Xo[Kl], Xo[Kl] = null, Kl--);
  }
  function Ne(e, t) {
    Kl++, Xo[Kl] = e.current, e.current = t;
  }
  var tn = en(null), Za = en(null), qn = en(null), Ju = en(null);
  function Pu(e, t) {
    switch (Ne(qn, t), Ne(Za, e), Ne(tn, null), t.nodeType) {
      case 9:
      case 11:
        e = (e = t.documentElement) && (e = e.namespaceURI) ? sp(e) : 0;
        break;
      default:
        if (e = t.tagName, t = t.namespaceURI)
          t = sp(t), e = fp(t, e);
        else
          switch (e) {
            case "svg":
              e = 1;
              break;
            case "math":
              e = 2;
              break;
            default:
              e = 0;
          }
    }
    We(tn), Ne(tn, e);
  }
  function $l() {
    We(tn), We(Za), We(qn);
  }
  function Qo(e) {
    var t = e.memoizedState;
    t !== null && (Ua._currentValue = t.memoizedState, Ne(Ju, e)), t = tn.current;
    var n = fp(t, e.type);
    t !== n && (Ne(Za, e), Ne(tn, n));
  }
  function ku(e) {
    Za.current === e && (We(tn), We(Za)), Ju.current === e && (We(Ju), Ua._currentValue = _n);
  }
  var Fo, Mf;
  function Yn(e) {
    if (Fo === void 0)
      try {
        throw Error();
      } catch (n) {
        var t = n.stack.trim().match(/\n( *(at )?)/);
        Fo = t && t[1] || "", Mf = -1 < n.stack.indexOf(`
    at`) ? " (<anonymous>)" : -1 < n.stack.indexOf("@") ? "@unknown:0:0" : "";
      }
    return `
` + Fo + e + Mf;
  }
  var Zo = !1;
  function Ko(e, t) {
    if (!e || Zo) return "";
    Zo = !0;
    var n = Error.prepareStackTrace;
    Error.prepareStackTrace = void 0;
    try {
      var l = {
        DetermineComponentFrameRoot: function() {
          try {
            if (t) {
              var H = function() {
                throw Error();
              };
              if (Object.defineProperty(H.prototype, "props", {
                set: function() {
                  throw Error();
                }
              }), typeof Reflect == "object" && Reflect.construct) {
                try {
                  Reflect.construct(H, []);
                } catch (Y) {
                  var R = Y;
                }
                Reflect.construct(e, [], H);
              } else {
                try {
                  H.call();
                } catch (Y) {
                  R = Y;
                }
                H = !1;
                try {
                  var M = Object.getOwnPropertyDescriptor(
                    e.prototype,
                    "props"
                  );
                  Object.defineProperty(e.prototype, "props", {
                    configurable: !0,
                    set: function() {
                      throw Error();
                    }
                  }), H = !0, new e();
                } finally {
                  H && (M !== void 0 ? Object.defineProperty(e.prototype, "props", M) : delete e.prototype.props);
                }
              }
            } else {
              try {
                throw Error();
              } catch (Y) {
                R = Y;
              }
              (H = e()) && typeof H.catch == "function" && H.catch(function() {
              });
            }
          } catch (Y) {
            if (Y && R && typeof Y.stack == "string")
              return [Y.stack, R.stack];
          }
          return [null, null];
        }
      };
      l.DetermineComponentFrameRoot.displayName = "DetermineComponentFrameRoot";
      var u = Object.getOwnPropertyDescriptor(
        l.DetermineComponentFrameRoot,
        "name"
      );
      u && u.configurable && Object.defineProperty(
        l.DetermineComponentFrameRoot,
        "name",
        { value: "DetermineComponentFrameRoot" }
      );
      var i = l.DetermineComponentFrameRoot(), f = i[0], g = i[1];
      if (f && g) {
        var y = f.split(`
`), D = g.split(`
`);
        for (u = l = 0; l < y.length && !y[l].includes("DetermineComponentFrameRoot"); )
          l++;
        for (; u < D.length && !D[u].includes(
          "DetermineComponentFrameRoot"
        ); )
          u++;
        if (l === y.length || u === D.length)
          for (l = y.length - 1, u = D.length - 1; 1 <= l && 0 <= u && y[l] !== D[u]; )
            u--;
        for (; 1 <= l && 0 <= u; l--, u--)
          if (y[l] !== D[u]) {
            if (l !== 1 || u !== 1)
              do
                if (l--, u--, 0 > u || y[l] !== D[u]) {
                  var A = `
` + y[l].replace(" at new ", " at ");
                  return e.displayName && A.includes("<anonymous>") && (A = A.replace("<anonymous>", e.displayName)), A;
                }
              while (1 <= l && 0 <= u);
            break;
          }
      }
    } finally {
      Zo = !1, Error.prepareStackTrace = n;
    }
    return (n = e ? e.displayName || e.name : "") ? Yn(n) : "";
  }
  function e0(e, t) {
    switch (e.tag) {
      case 26:
      case 27:
      case 5:
        return Yn(e.type);
      case 16:
        return Yn("Lazy");
      case 13:
        return e.child !== t && t !== null ? Yn("Suspense Fallback") : Yn("Suspense");
      case 19:
        return Yn("SuspenseList");
      case 0:
      case 15:
        return Ko(e.type, !1);
      case 11:
        return Ko(e.type.render, !1);
      case 1:
        return Ko(e.type, !0);
      case 31:
        return Yn("Activity");
      case 30:
        return Yn("ViewTransition");
      default:
        return "";
    }
  }
  function Af(e) {
    try {
      var t = "", n = null;
      do
        t += e0(e, n), n = e, e = e.return;
      while (e);
      return t;
    } catch (l) {
      return `
Error generating stack: ` + l.message + `
` + l.stack;
    }
  }
  var $o = Object.prototype.hasOwnProperty, Io = a.unstable_scheduleCallback, Jo = a.unstable_cancelCallback, t0 = a.unstable_shouldYield, n0 = a.unstable_requestPaint, _t = a.unstable_now, l0 = a.unstable_getCurrentPriorityLevel, Nf = a.unstable_ImmediatePriority, jf = a.unstable_UserBlockingPriority, Wu = a.unstable_NormalPriority, a0 = a.unstable_LowPriority, Uf = a.unstable_IdlePriority, u0 = a.log, i0 = a.unstable_setDisableYieldValue, Ka = null, bt = null;
  function Xn(e) {
    if (typeof u0 == "function" && i0(e), bt && typeof bt.setStrictMode == "function")
      try {
        bt.setStrictMode(Ka, e);
      } catch {
      }
  }
  var Ct = Math.clz32 ? Math.clz32 : c0, o0 = Math.log, r0 = Math.LN2;
  function c0(e) {
    return e >>>= 0, e === 0 ? 32 : 31 - (o0(e) / r0 | 0) | 0;
  }
  var ei = 256, ti = 262144, ni = 4194304;
  function bl(e) {
    var t = e & 42;
    if (t !== 0) return t;
    switch (e & -e) {
      case 1:
        return 1;
      case 2:
        return 2;
      case 4:
        return 4;
      case 8:
        return 8;
      case 16:
        return 16;
      case 32:
        return 32;
      case 64:
        return 64;
      case 128:
        return 128;
      case 256:
      case 512:
      case 1024:
      case 2048:
      case 4096:
      case 8192:
      case 16384:
      case 32768:
      case 65536:
      case 131072:
        return e & -e;
      case 262144:
      case 524288:
      case 1048576:
      case 2097152:
        return e & 3932160;
      case 4194304:
      case 8388608:
      case 16777216:
      case 33554432:
        return e & 62914560;
      case 67108864:
        return 67108864;
      case 134217728:
        return 134217728;
      case 268435456:
        return 268435456;
      case 536870912:
        return 536870912;
      case 1073741824:
        return 0;
      default:
        return e;
    }
  }
  function li(e, t, n) {
    var l = e.pendingLanes;
    if (l === 0) return 0;
    var u = 0, i = e.suspendedLanes, f = e.pingedLanes;
    e = e.warmLanes;
    var g = l & 134217727;
    return g !== 0 ? (l = g & ~i, l !== 0 ? u = bl(l) : (f &= g, f !== 0 ? u = bl(f) : n || (n = g & ~e, n !== 0 && (u = bl(n))))) : (g = l & ~i, g !== 0 ? u = bl(g) : f !== 0 ? u = bl(f) : n || (n = l & ~e, n !== 0 && (u = bl(n)))), u === 0 ? 0 : t !== 0 && t !== u && (t & i) === 0 && (i = u & -u, n = t & -t, i >= n || i === 32 && (n & 4194048) !== 0) ? t : u;
  }
  function $a(e, t) {
    return (e.pendingLanes & ~(e.suspendedLanes & ~e.pingedLanes) & t) === 0;
  }
  function Hf(e, t) {
    (t & 8) !== 0 && (t |= t & 32);
    var n = e.entangledLanes;
    if (n !== 0)
      for (e = e.entanglements, n &= t; 0 < n; ) {
        var l = 31 - Ct(n), u = 1 << l;
        t |= e[l], n &= ~u;
      }
    return t;
  }
  function s0(e, t) {
    switch (e) {
      case 1:
      case 2:
      case 4:
      case 8:
      case 64:
        return t + 250;
      case 16:
      case 32:
      case 128:
      case 256:
      case 512:
      case 1024:
      case 2048:
      case 4096:
      case 8192:
      case 16384:
      case 32768:
      case 65536:
      case 131072:
      case 262144:
      case 524288:
      case 1048576:
      case 2097152:
        return t + 5e3;
      case 4194304:
      case 8388608:
      case 16777216:
      case 33554432:
        return -1;
      case 67108864:
      case 134217728:
      case 268435456:
      case 536870912:
      case 1073741824:
        return -1;
      default:
        return -1;
    }
  }
  function Vf() {
    var e = ni;
    return ni <<= 1, (ni & 62914560) === 0 && (ni = 4194304), e;
  }
  function Po(e) {
    for (var t = [], n = 0; 31 > n; n++) t.push(e);
    return t;
  }
  function Ia(e, t) {
    e.pendingLanes |= t, t !== 268435456 && (e.suspendedLanes = 0, e.pingedLanes = 0, e.warmLanes = 0);
  }
  function f0(e, t, n, l, u, i) {
    var f = e.pendingLanes;
    e.pendingLanes = n, e.suspendedLanes = 0, e.pingedLanes = 0, e.warmLanes = 0, e.expiredLanes &= n, e.entangledLanes &= n, e.errorRecoveryDisabledLanes &= n, e.shellSuspendCounter = 0;
    var g = e.entanglements, y = e.expirationTimes, D = e.hiddenUpdates;
    for (n = f & ~n; 0 < n; ) {
      var A = 31 - Ct(n), H = 1 << A;
      g[A] = 0, y[A] = -1;
      var R = D[A];
      if (R !== null)
        for (D[A] = null, A = 0; A < R.length; A++) {
          var M = R[A];
          M !== null && (M.lane &= -536870913);
        }
      n &= ~H;
    }
    l !== 0 && Lf(e, l, 0), i !== 0 && u === 0 && e.tag !== 0 && (e.suspendedLanes |= i & ~(f & ~t));
  }
  function Lf(e, t, n) {
    e.pendingLanes |= t, e.suspendedLanes &= ~t;
    var l = 31 - Ct(t);
    e.entangledLanes |= t, e.entanglements[l] = e.entanglements[l] | 1073741824 | n & 261930;
  }
  function Bf(e, t) {
    var n = e.entangledLanes |= t;
    for (e = e.entanglements; n; ) {
      var l = 31 - Ct(n), u = 1 << l;
      u & t | e[l] & t && (e[l] |= t), n &= ~u;
    }
  }
  function Gf(e, t) {
    var n = t & -t;
    return n = (n & 42) !== 0 ? 1 : ko(n), (n & (e.suspendedLanes | t)) !== 0 ? 0 : n;
  }
  function ko(e) {
    switch (e) {
      case 2:
        e = 1;
        break;
      case 8:
        e = 4;
        break;
      case 32:
        e = 16;
        break;
      case 256:
      case 512:
      case 1024:
      case 2048:
      case 4096:
      case 8192:
      case 16384:
      case 32768:
      case 65536:
      case 131072:
      case 262144:
      case 524288:
      case 1048576:
      case 2097152:
      case 4194304:
      case 8388608:
      case 16777216:
      case 33554432:
        e = 128;
        break;
      case 268435456:
        e = 134217728;
        break;
      default:
        e = 0;
    }
    return e;
  }
  function Wo(e) {
    return e &= -e, 2 < e ? 8 < e ? (e & 134217727) !== 0 ? 32 : 268435456 : 8 : 2;
  }
  function qf() {
    var e = oe.p;
    return e !== 0 ? e : (e = window.event, e === void 0 ? 32 : $p(e.type));
  }
  function Yf(e, t) {
    var n = oe.p;
    try {
      return oe.p = e, t();
    } finally {
      oe.p = n;
    }
  }
  var bn = Math.random().toString(36).slice(2), et = "__reactFiber$" + bn, gt = "__reactProps$" + bn, Il = "__reactContainer$" + bn, Xf = "__reactEvents$" + bn, d0 = "__reactListeners$" + bn, g0 = "__reactHandles$" + bn, Qf = "__reactResources$" + bn, Ja = "__reactMarker$" + bn, ai = "__reactLoad$" + bn;
  function ui(e) {
    delete e[et], delete e[gt], delete e[d0], delete e[g0];
  }
  function Cl(e) {
    var t;
    if (t = e[et]) return t;
    for (var n = e.parentNode; n; ) {
      if (t = n[Il] || n[et]) {
        if (n = t.alternate, t.child !== null || n !== null && n.child !== null)
          for (e = Op(e); e !== null; ) {
            if (n = e[et]) return n;
            e = Op(e);
          }
        return t;
      }
      e = n, n = e.parentNode;
    }
    return null;
  }
  function Jl(e) {
    if (e = e[et] || e[Il]) {
      var t = e.tag;
      if (t === 5 || t === 6 || t === 13 || t === 31 || t === 26 || t === 27 || t === 3)
        return e;
    }
    return null;
  }
  function Pa(e) {
    var t = e.tag;
    if (t === 5 || t === 26 || t === 27 || t === 6) return e.stateNode;
    throw Error(c(33));
  }
  function Pl(e) {
    var t = e[Qf];
    return t || (t = e[Qf] = { hoistableStyles: /* @__PURE__ */ new Map(), hoistableScripts: /* @__PURE__ */ new Map() }), t;
  }
  function Ie(e) {
    e[Ja] = !0;
  }
  function Ff(e) {
    e[ai] = void 0;
  }
  var Zf = /* @__PURE__ */ new Set(), Kf = {};
  function El(e, t) {
    kl(e, t), kl(e + "Capture", t);
  }
  function kl(e, t) {
    for (Kf[e] = t, e = 0; e < t.length; e++)
      Zf.add(t[e]);
  }
  var m0 = RegExp(
    "^[:A-Z_a-z\\u00C0-\\u00D6\\u00D8-\\u00F6\\u00F8-\\u02FF\\u0370-\\u037D\\u037F-\\u1FFF\\u200C-\\u200D\\u2070-\\u218F\\u2C00-\\u2FEF\\u3001-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFFD][:A-Z_a-z\\u00C0-\\u00D6\\u00D8-\\u00F6\\u00F8-\\u02FF\\u0370-\\u037D\\u037F-\\u1FFF\\u200C-\\u200D\\u2070-\\u218F\\u2C00-\\u2FEF\\u3001-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFFD\\-.0-9\\u00B7\\u0300-\\u036F\\u203F-\\u2040]*$"
  ), $f = {}, If = {};
  function p0(e) {
    return $o.call(If, e) ? !0 : $o.call($f, e) ? !1 : m0.test(e) ? If[e] = !0 : ($f[e] = !0, !1);
  }
  var Ce = !1;
  function Jf() {
    var e = Ce;
    return Ce = !1, e;
  }
  function ii(e, t, n) {
    if (p0(t))
      if (n === null) e.removeAttribute(t);
      else {
        switch (typeof n) {
          case "undefined":
          case "function":
          case "symbol":
            e.removeAttribute(t);
            return;
          case "boolean":
            var l = t.toLowerCase().slice(0, 5);
            if (l !== "data-" && l !== "aria-") {
              e.removeAttribute(t);
              return;
            }
        }
        e.setAttribute(t, n);
      }
  }
  function oi(e, t, n) {
    if (n === null) e.removeAttribute(t);
    else {
      switch (typeof n) {
        case "undefined":
        case "function":
        case "symbol":
        case "boolean":
          e.removeAttribute(t);
          return;
      }
      e.setAttribute(t, n);
    }
  }
  function Cn(e, t, n, l) {
    if (l === null) e.removeAttribute(n);
    else {
      switch (typeof l) {
        case "undefined":
        case "function":
        case "symbol":
        case "boolean":
          e.removeAttribute(n);
          return;
      }
      e.setAttributeNS(t, n, l);
    }
  }
  function Et(e) {
    switch (typeof e) {
      case "bigint":
      case "boolean":
      case "number":
      case "string":
      case "undefined":
        return e;
      case "object":
        return e;
      default:
        return "";
    }
  }
  function Pf(e) {
    var t = e.type;
    return (e = e.nodeName) && e.toLowerCase() === "input" && (t === "checkbox" || t === "radio");
  }
  function v0(e, t, n) {
    var l = Object.getOwnPropertyDescriptor(
      e.constructor.prototype,
      t
    );
    if (!e.hasOwnProperty(t) && typeof l < "u" && typeof l.get == "function" && typeof l.set == "function") {
      var u = l.get, i = l.set;
      return Object.defineProperty(e, t, {
        configurable: !0,
        get: function() {
          return u.call(this);
        },
        set: function(f) {
          n = "" + f, i.call(this, f);
        }
      }), Object.defineProperty(e, t, {
        enumerable: l.enumerable
      }), {
        getValue: function() {
          return n;
        },
        setValue: function(f) {
          n = "" + f;
        },
        stopTracking: function() {
          e._valueTracker = null, delete e[t];
        }
      };
    }
  }
  function er(e) {
    if (!e._valueTracker) {
      var t = Pf(e) ? "checked" : "value";
      e._valueTracker = v0(
        e,
        t,
        "" + e[t]
      );
    }
  }
  function kf(e) {
    if (!e) return !1;
    var t = e._valueTracker;
    if (!t) return !0;
    var n = t.getValue(), l = "";
    return e && (l = Pf(e) ? e.checked ? "true" : "false" : e.value), e = l, e !== n ? (t.setValue(e), !0) : !1;
  }
  var h0 = /[\n"\\]/g;
  function Nt(e) {
    return e.replace(
      h0,
      function(t) {
        return "\\" + t.charCodeAt(0).toString(16) + " ";
      }
    );
  }
  function tr(e, t, n, l, u, i, f, g) {
    e.name = "", f != null && typeof f != "function" && typeof f != "symbol" && typeof f != "boolean" ? e.type = f : e.removeAttribute("type"), t != null ? f === "number" ? (t === 0 && e.value === "" || e.value != t) && (e.value = "" + Et(t)) : e.value !== "" + Et(t) && (e.value = "" + Et(t)) : f !== "submit" && f !== "reset" || e.removeAttribute("value"), t != null ? f === "number" && e.value == t ? nr(e, Et(e.value)) : nr(e, Et(t)) : n != null ? nr(e, Et(n)) : l != null && e.removeAttribute("value"), u == null && i != null && (e.defaultChecked = !!i), u != null && (e.checked = u && typeof u != "function" && typeof u != "symbol"), g != null && typeof g != "function" && typeof g != "symbol" && typeof g != "boolean" ? e.name = "" + Et(g) : e.removeAttribute("name");
  }
  function Wf(e, t, n, l, u, i, f, g) {
    if (i != null && typeof i != "function" && typeof i != "symbol" && typeof i != "boolean" && (e.type = i), t != null || n != null) {
      if (!(i !== "submit" && i !== "reset" || t != null)) {
        er(e);
        return;
      }
      n = n != null ? "" + Et(n) : "", t = t != null ? "" + Et(t) : n, g || t === e.value || (e.value = t), e.defaultValue = t;
    }
    l = l ?? u, l = typeof l != "function" && typeof l != "symbol" && !!l, e.checked = g ? e.checked : !!l, e.defaultChecked = !!l, f != null && typeof f != "function" && typeof f != "symbol" && typeof f != "boolean" && (e.name = f), er(e);
  }
  function nr(e, t) {
    e.defaultValue !== "" + t && (e.defaultValue = "" + t);
  }
  function Wl(e, t, n, l) {
    if (e = e.options, t) {
      t = {};
      for (var u = 0; u < n.length; u++)
        t["$" + n[u]] = !0;
      for (n = 0; n < e.length; n++)
        u = t.hasOwnProperty("$" + e[n].value), e[n].selected !== u && (e[n].selected = u), u && l && (e[n].defaultSelected = !0);
    } else {
      for (n = "" + Et(n), t = null, u = 0; u < e.length; u++) {
        if (e[u].value === n) {
          e[u].selected = !0, l && (e[u].defaultSelected = !0);
          return;
        }
        t !== null || e[u].disabled || (t = e[u]);
      }
      t !== null && (t.selected = !0);
    }
  }
  function ed(e, t, n) {
    if (t != null && (t = "" + Et(t), t !== e.value && (e.value = t), n == null)) {
      e.defaultValue !== t && (e.defaultValue = t);
      return;
    }
    e.defaultValue = n != null ? "" + Et(n) : "";
  }
  function td(e, t, n, l) {
    if (t == null) {
      if (l != null) {
        if (n != null) throw Error(c(92));
        if (Ee(l)) {
          if (1 < l.length) throw Error(c(93));
          l = l[0];
        }
        n = l;
      }
      n == null && (n = ""), t = n;
    }
    n = Et(t), e.defaultValue = n, l = e.textContent, l === n && l !== "" && l !== null && (e.value = l), er(e);
  }
  function ea(e, t) {
    if (t) {
      var n = e.firstChild;
      if (n && n === e.lastChild && n.nodeType === 3) {
        n.nodeValue = t;
        return;
      }
    }
    e.textContent = t;
  }
  var y0 = new Set(
    "animationIterationCount aspectRatio borderImageOutset borderImageSlice borderImageWidth boxFlex boxFlexGroup boxOrdinalGroup columnCount columns flex flexGrow flexPositive flexShrink flexNegative flexOrder gridArea gridRow gridRowEnd gridRowSpan gridRowStart gridColumn gridColumnEnd gridColumnSpan gridColumnStart fontWeight lineClamp lineHeight opacity order orphans scale tabSize widows zIndex zoom fillOpacity floodOpacity stopOpacity strokeDasharray strokeDashoffset strokeMiterlimit strokeOpacity strokeWidth MozAnimationIterationCount MozBoxFlex MozBoxFlexGroup MozLineClamp msAnimationIterationCount msFlex msZoom msFlexGrow msFlexNegative msFlexOrder msFlexPositive msFlexShrink msGridColumn msGridColumnSpan msGridRow msGridRowSpan WebkitAnimationIterationCount WebkitBoxFlex WebKitBoxFlexGroup WebkitBoxOrdinalGroup WebkitColumnCount WebkitColumns WebkitFlex WebkitFlexGrow WebkitFlexPositive WebkitFlexShrink WebkitLineClamp".split(
      " "
    )
  );
  function nd(e, t, n) {
    var l = t.indexOf("--") === 0;
    n == null || typeof n == "boolean" || n === "" ? l ? e.setProperty(t, "") : t === "float" ? e.cssFloat = "" : e[t] = "" : l ? e.setProperty(t, n) : typeof n != "number" || n === 0 || y0.has(t) ? t === "float" ? e.cssFloat = n : e[t] = ("" + n).trim() : e[t] = n + "px";
  }
  function ld(e, t, n) {
    if (t != null && typeof t != "object")
      throw Error(c(62));
    if (e = e.style, n != null) {
      for (var l in n)
        !n.hasOwnProperty(l) || t != null && t.hasOwnProperty(l) || (l.indexOf("--") === 0 ? e.setProperty(l, "") : l === "float" ? e.cssFloat = "" : e[l] = "", Ce = !0);
      for (var u in t)
        l = t[u], t.hasOwnProperty(u) && n[u] !== l && (nd(e, u, l), Ce = !0);
    } else
      for (var i in t)
        t.hasOwnProperty(i) && nd(e, i, t[i]);
  }
  function lr(e) {
    if (e.indexOf("-") === -1) return !1;
    switch (e) {
      case "annotation-xml":
      case "color-profile":
      case "font-face":
      case "font-face-src":
      case "font-face-uri":
      case "font-face-format":
      case "font-face-name":
      case "missing-glyph":
        return !1;
      default:
        return !0;
    }
  }
  var S0 = /* @__PURE__ */ new Map([
    ["acceptCharset", "accept-charset"],
    ["htmlFor", "for"],
    ["httpEquiv", "http-equiv"],
    ["crossOrigin", "crossorigin"],
    ["accentHeight", "accent-height"],
    ["alignmentBaseline", "alignment-baseline"],
    ["arabicForm", "arabic-form"],
    ["baselineShift", "baseline-shift"],
    ["capHeight", "cap-height"],
    ["clipPath", "clip-path"],
    ["clipRule", "clip-rule"],
    ["colorInterpolation", "color-interpolation"],
    ["colorInterpolationFilters", "color-interpolation-filters"],
    ["colorProfile", "color-profile"],
    ["colorRendering", "color-rendering"],
    ["dominantBaseline", "dominant-baseline"],
    ["enableBackground", "enable-background"],
    ["fillOpacity", "fill-opacity"],
    ["fillRule", "fill-rule"],
    ["floodColor", "flood-color"],
    ["floodOpacity", "flood-opacity"],
    ["fontFamily", "font-family"],
    ["fontSize", "font-size"],
    ["fontSizeAdjust", "font-size-adjust"],
    ["fontStretch", "font-stretch"],
    ["fontStyle", "font-style"],
    ["fontVariant", "font-variant"],
    ["fontWeight", "font-weight"],
    ["glyphName", "glyph-name"],
    ["glyphOrientationHorizontal", "glyph-orientation-horizontal"],
    ["glyphOrientationVertical", "glyph-orientation-vertical"],
    ["horizAdvX", "horiz-adv-x"],
    ["horizOriginX", "horiz-origin-x"],
    ["imageRendering", "image-rendering"],
    ["letterSpacing", "letter-spacing"],
    ["lightingColor", "lighting-color"],
    ["markerEnd", "marker-end"],
    ["markerMid", "marker-mid"],
    ["markerStart", "marker-start"],
    ["maskType", "mask-type"],
    ["overlinePosition", "overline-position"],
    ["overlineThickness", "overline-thickness"],
    ["paintOrder", "paint-order"],
    ["panose-1", "panose-1"],
    ["pointerEvents", "pointer-events"],
    ["renderingIntent", "rendering-intent"],
    ["shapeRendering", "shape-rendering"],
    ["stopColor", "stop-color"],
    ["stopOpacity", "stop-opacity"],
    ["strikethroughPosition", "strikethrough-position"],
    ["strikethroughThickness", "strikethrough-thickness"],
    ["strokeDasharray", "stroke-dasharray"],
    ["strokeDashoffset", "stroke-dashoffset"],
    ["strokeLinecap", "stroke-linecap"],
    ["strokeLinejoin", "stroke-linejoin"],
    ["strokeMiterlimit", "stroke-miterlimit"],
    ["strokeOpacity", "stroke-opacity"],
    ["strokeWidth", "stroke-width"],
    ["textAnchor", "text-anchor"],
    ["textDecoration", "text-decoration"],
    ["textRendering", "text-rendering"],
    ["transformOrigin", "transform-origin"],
    ["underlinePosition", "underline-position"],
    ["underlineThickness", "underline-thickness"],
    ["unicodeBidi", "unicode-bidi"],
    ["unicodeRange", "unicode-range"],
    ["unitsPerEm", "units-per-em"],
    ["vAlphabetic", "v-alphabetic"],
    ["vHanging", "v-hanging"],
    ["vIdeographic", "v-ideographic"],
    ["vMathematical", "v-mathematical"],
    ["vectorEffect", "vector-effect"],
    ["vertAdvY", "vert-adv-y"],
    ["vertOriginX", "vert-origin-x"],
    ["vertOriginY", "vert-origin-y"],
    ["wordSpacing", "word-spacing"],
    ["writingMode", "writing-mode"],
    ["xmlnsXlink", "xmlns:xlink"],
    ["xHeight", "x-height"]
  ]), _0 = /^[\u0000-\u001F ]*j[\r\n\t]*a[\r\n\t]*v[\r\n\t]*a[\r\n\t]*s[\r\n\t]*c[\r\n\t]*r[\r\n\t]*i[\r\n\t]*p[\r\n\t]*t[\r\n\t]*:/i;
  function ri(e) {
    return _0.test("" + e) ? "javascript:throw new Error('React has blocked a javascript: URL as a security precaution.')" : e;
  }
  function nn() {
  }
  var ar = null;
  function ur(e) {
    return e = e.target || e.srcElement || window, e.correspondingUseElement && (e = e.correspondingUseElement), e.nodeType === 3 ? e.parentNode : e;
  }
  var ta = null, na = null;
  function ad(e) {
    var t = Jl(e);
    if (t && (e = t.stateNode)) {
      var n = e[gt] || null;
      e: switch (e = t.stateNode, t.type) {
        case "input":
          if (tr(
            e,
            n.value,
            n.defaultValue,
            n.defaultValue,
            n.checked,
            n.defaultChecked,
            n.type,
            n.name
          ), t = n.name, n.type === "radio" && t != null) {
            for (n = e; n.parentNode; ) n = n.parentNode;
            for (n = n.querySelectorAll(
              'input[name="' + Nt(
                "" + t
              ) + '"][type="radio"]'
            ), t = 0; t < n.length; t++) {
              var l = n[t];
              if (l !== e && l.form === e.form) {
                var u = l[gt] || null;
                if (!u) throw Error(c(90));
                tr(
                  l,
                  u.value,
                  u.defaultValue,
                  u.defaultValue,
                  u.checked,
                  u.defaultChecked,
                  u.type,
                  u.name
                );
              }
            }
            for (t = 0; t < n.length; t++)
              l = n[t], l.form === e.form && kf(l);
          }
          break e;
        case "textarea":
          ed(e, n.value, n.defaultValue);
          break e;
        case "select":
          t = n.value, t != null && Wl(e, !!n.multiple, t, !1);
      }
    }
  }
  var ir = !1;
  function ud(e, t, n) {
    if (ir) return e(t, n);
    ir = !0;
    try {
      var l = e(t);
      return l;
    } finally {
      if (ir = !1, (ta !== null || na !== null) && (ro(), ta && (t = ta, e = na, na = ta = null, ad(t), e)))
        for (t = 0; t < e.length; t++) ad(e[t]);
    }
  }
  function ka(e, t) {
    var n = e.stateNode;
    if (n === null) return null;
    var l = n[gt] || null;
    if (l === null) return null;
    n = l[t];
    e: switch (t) {
      case "onClick":
      case "onClickCapture":
      case "onDoubleClick":
      case "onDoubleClickCapture":
      case "onMouseDown":
      case "onMouseDownCapture":
      case "onMouseMove":
      case "onMouseMoveCapture":
      case "onMouseUp":
      case "onMouseUpCapture":
      case "onMouseEnter":
        (l = !l.disabled) || (e = e.type, l = !(e === "button" || e === "input" || e === "select" || e === "textarea")), e = !l;
        break e;
      default:
        e = !1;
    }
    if (e) return null;
    if (n && typeof n != "function")
      throw Error(
        c(231, t, typeof n)
      );
    return n;
  }
  var En = !(typeof window > "u" || typeof window.document > "u" || typeof window.document.createElement > "u"), or = !1;
  if (En)
    try {
      var Wa = {};
      Object.defineProperty(Wa, "passive", {
        get: function() {
          or = !0;
        }
      }), window.addEventListener("test", Wa, Wa), window.removeEventListener("test", Wa, Wa);
    } catch {
      or = !1;
    }
  var Qn = null, rr = null, ci = null;
  function id() {
    if (ci) return ci;
    var e, t = rr, n = t.length, l, u = "value" in Qn ? Qn.value : Qn.textContent, i = u.length;
    for (e = 0; e < n && t[e] === u[e]; e++) ;
    var f = n - e;
    for (l = 1; l <= f && t[n - l] === u[i - l]; l++) ;
    return ci = u.slice(e, 1 < l ? 1 - l : void 0);
  }
  function si(e) {
    var t = e.keyCode;
    return "charCode" in e ? (e = e.charCode, e === 0 && t === 13 && (e = 13)) : e = t, e === 10 && (e = 13), 32 <= e || e === 13 ? e : 0;
  }
  function fi() {
    return !0;
  }
  function od() {
    return !1;
  }
  function ct(e) {
    function t(n, l, u, i, f) {
      this._reactName = n, this._targetInst = u, this.type = l, this.nativeEvent = i, this.target = f, this.currentTarget = null;
      for (var g in e)
        e.hasOwnProperty(g) && (n = e[g], this[g] = n ? n(i) : i[g]);
      return this.isDefaultPrevented = (i.defaultPrevented != null ? i.defaultPrevented : i.returnValue === !1) ? fi : od, this.isPropagationStopped = od, this;
    }
    return q(t.prototype, {
      preventDefault: function() {
        this.defaultPrevented = !0;
        var n = this.nativeEvent;
        n && (n.preventDefault ? n.preventDefault() : typeof n.returnValue != "unknown" && (n.returnValue = !1), this.isDefaultPrevented = fi);
      },
      stopPropagation: function() {
        var n = this.nativeEvent;
        n && (n.stopPropagation ? n.stopPropagation() : typeof n.cancelBubble != "unknown" && (n.cancelBubble = !0), this.isPropagationStopped = fi);
      },
      persist: function() {
      },
      isPersistent: fi
    }), t;
  }
  var Fn = {
    eventPhase: 0,
    bubbles: 0,
    cancelable: 0,
    timeStamp: function(e) {
      return e.timeStamp || Date.now();
    },
    defaultPrevented: 0,
    isTrusted: 0
  }, di = ct(Fn), eu = q({}, Fn, { view: 0, detail: 0 }), b0 = ct(eu), cr, sr, tu, gi = q({}, eu, {
    screenX: 0,
    screenY: 0,
    clientX: 0,
    clientY: 0,
    pageX: 0,
    pageY: 0,
    ctrlKey: 0,
    shiftKey: 0,
    altKey: 0,
    metaKey: 0,
    getModifierState: dr,
    button: 0,
    buttons: 0,
    relatedTarget: function(e) {
      return e.relatedTarget === void 0 ? e.fromElement === e.srcElement ? e.toElement : e.fromElement : e.relatedTarget;
    },
    movementX: function(e) {
      return "movementX" in e ? e.movementX : (e !== tu && (tu && e.type === "mousemove" ? (cr = e.screenX - tu.screenX, sr = e.screenY - tu.screenY) : sr = cr = 0, tu = e), cr);
    },
    movementY: function(e) {
      return "movementY" in e ? e.movementY : sr;
    }
  }), rd = ct(gi), C0 = q({}, gi, { dataTransfer: 0 }), E0 = ct(C0), x0 = q({}, eu, { relatedTarget: 0 }), fr = ct(x0), R0 = q({}, Fn, {
    animationName: 0,
    elapsedTime: 0,
    pseudoElement: 0
  }), T0 = ct(R0), D0 = q({}, Fn, {
    clipboardData: function(e) {
      return "clipboardData" in e ? e.clipboardData : window.clipboardData;
    }
  }), O0 = ct(D0), w0 = q({}, Fn, { data: 0 }), cd = ct(w0), z0 = {
    Esc: "Escape",
    Spacebar: " ",
    Left: "ArrowLeft",
    Up: "ArrowUp",
    Right: "ArrowRight",
    Down: "ArrowDown",
    Del: "Delete",
    Win: "OS",
    Menu: "ContextMenu",
    Apps: "ContextMenu",
    Scroll: "ScrollLock",
    MozPrintableKey: "Unidentified"
  }, M0 = {
    8: "Backspace",
    9: "Tab",
    12: "Clear",
    13: "Enter",
    16: "Shift",
    17: "Control",
    18: "Alt",
    19: "Pause",
    20: "CapsLock",
    27: "Escape",
    32: " ",
    33: "PageUp",
    34: "PageDown",
    35: "End",
    36: "Home",
    37: "ArrowLeft",
    38: "ArrowUp",
    39: "ArrowRight",
    40: "ArrowDown",
    45: "Insert",
    46: "Delete",
    112: "F1",
    113: "F2",
    114: "F3",
    115: "F4",
    116: "F5",
    117: "F6",
    118: "F7",
    119: "F8",
    120: "F9",
    121: "F10",
    122: "F11",
    123: "F12",
    144: "NumLock",
    145: "ScrollLock",
    224: "Meta"
  }, A0 = {
    Alt: "altKey",
    Control: "ctrlKey",
    Meta: "metaKey",
    Shift: "shiftKey"
  };
  function N0(e) {
    var t = this.nativeEvent;
    return t.getModifierState ? t.getModifierState(e) : (e = A0[e]) ? !!t[e] : !1;
  }
  function dr() {
    return N0;
  }
  var j0 = q({}, eu, {
    key: function(e) {
      if (e.key) {
        var t = z0[e.key] || e.key;
        if (t !== "Unidentified") return t;
      }
      return e.type === "keypress" ? (e = si(e), e === 13 ? "Enter" : String.fromCharCode(e)) : e.type === "keydown" || e.type === "keyup" ? M0[e.keyCode] || "Unidentified" : "";
    },
    code: 0,
    location: 0,
    ctrlKey: 0,
    shiftKey: 0,
    altKey: 0,
    metaKey: 0,
    repeat: 0,
    locale: 0,
    getModifierState: dr,
    charCode: function(e) {
      return e.type === "keypress" ? si(e) : 0;
    },
    keyCode: function(e) {
      return e.type === "keydown" || e.type === "keyup" ? e.keyCode : 0;
    },
    which: function(e) {
      return e.type === "keypress" ? si(e) : e.type === "keydown" || e.type === "keyup" ? e.keyCode : 0;
    }
  }), U0 = ct(j0), H0 = q({}, gi, {
    pointerId: 0,
    width: 0,
    height: 0,
    pressure: 0,
    tangentialPressure: 0,
    tiltX: 0,
    tiltY: 0,
    twist: 0,
    pointerType: 0,
    isPrimary: 0
  }), sd = ct(H0), V0 = q({}, Fn, { submitter: 0 }), L0 = ct(V0), B0 = q({}, eu, {
    touches: 0,
    targetTouches: 0,
    changedTouches: 0,
    altKey: 0,
    metaKey: 0,
    ctrlKey: 0,
    shiftKey: 0,
    getModifierState: dr
  }), G0 = ct(B0), q0 = q({}, Fn, {
    propertyName: 0,
    elapsedTime: 0,
    pseudoElement: 0
  }), Y0 = ct(q0), X0 = q({}, gi, {
    deltaX: function(e) {
      return "deltaX" in e ? e.deltaX : "wheelDeltaX" in e ? -e.wheelDeltaX : 0;
    },
    deltaY: function(e) {
      return "deltaY" in e ? e.deltaY : "wheelDeltaY" in e ? -e.wheelDeltaY : "wheelDelta" in e ? -e.wheelDelta : 0;
    },
    deltaZ: 0,
    deltaMode: 0
  }), Q0 = ct(X0), F0 = q({}, Fn, {
    newState: 0,
    oldState: 0,
    source: 0
  }), Z0 = ct(F0), K0 = [9, 13, 27, 32], gr = En && "CompositionEvent" in window, nu = null;
  En && "documentMode" in document && (nu = document.documentMode);
  var $0 = En && "TextEvent" in window && !nu, fd = En && (!gr || nu && 8 < nu && 11 >= nu), dd = " ", gd = !1;
  function md(e, t) {
    switch (e) {
      case "keyup":
        return K0.indexOf(t.keyCode) !== -1;
      case "keydown":
        return t.keyCode !== 229;
      case "keypress":
      case "mousedown":
      case "focusout":
        return !0;
      default:
        return !1;
    }
  }
  function pd(e) {
    return e = e.detail, typeof e == "object" && "data" in e ? e.data : null;
  }
  var la = !1;
  function I0(e, t) {
    switch (e) {
      case "compositionend":
        return pd(t);
      case "keypress":
        return t.which !== 32 ? null : (gd = !0, dd);
      case "textInput":
        return e = t.data, e === dd && gd ? null : e;
      default:
        return null;
    }
  }
  function J0(e, t) {
    if (la)
      return e === "compositionend" || !gr && md(e, t) ? (e = id(), ci = rr = Qn = null, la = !1, e) : null;
    switch (e) {
      case "paste":
        return null;
      case "keypress":
        if (!(t.ctrlKey || t.altKey || t.metaKey) || t.ctrlKey && t.altKey) {
          if (t.char && 1 < t.char.length)
            return t.char;
          if (t.which) return String.fromCharCode(t.which);
        }
        return null;
      case "compositionend":
        return fd && t.locale !== "ko" ? null : t.data;
      default:
        return null;
    }
  }
  var P0 = {
    color: !0,
    date: !0,
    datetime: !0,
    "datetime-local": !0,
    email: !0,
    month: !0,
    number: !0,
    password: !0,
    range: !0,
    search: !0,
    tel: !0,
    text: !0,
    time: !0,
    url: !0,
    week: !0
  };
  function vd(e) {
    var t = e && e.nodeName && e.nodeName.toLowerCase();
    return t === "input" ? !!P0[e.type] : t === "textarea";
  }
  function hd(e, t, n, l) {
    ta ? na ? na.push(l) : na = [l] : ta = l, t = po(t, "onChange"), 0 < t.length && (n = new di(
      "onChange",
      "change",
      null,
      n,
      l
    ), e.push({ event: n, listeners: t }));
  }
  var lu = null, au = null;
  function k0(e) {
    ap(e, 0);
  }
  function mi(e) {
    var t = Pa(e);
    if (kf(t)) return e;
  }
  function yd(e, t) {
    if (e === "change") return t;
  }
  var Sd = !1;
  if (En) {
    var mr;
    if (En) {
      var pr = "oninput" in document;
      if (!pr) {
        var _d = document.createElement("div");
        _d.setAttribute("oninput", "return;"), pr = typeof _d.oninput == "function";
      }
      mr = pr;
    } else mr = !1;
    Sd = mr && (!document.documentMode || 9 < document.documentMode);
  }
  function bd() {
    lu && (lu.detachEvent("onpropertychange", Cd), au = lu = null);
  }
  function Cd(e) {
    if (e.propertyName === "value" && mi(au)) {
      var t = [];
      hd(
        t,
        au,
        e,
        ur(e)
      ), ud(k0, t);
    }
  }
  function W0(e, t, n) {
    e === "focusin" ? (bd(), lu = t, au = n, lu.attachEvent("onpropertychange", Cd)) : e === "focusout" && bd();
  }
  function ey(e) {
    if (e === "selectionchange" || e === "keyup" || e === "keydown")
      return mi(au);
  }
  function ty(e, t) {
    if (e === "click") return mi(t);
  }
  function ny(e, t) {
    if (e === "input" || e === "change")
      return mi(t);
  }
  function ly(e, t) {
    return e === t && (e !== 0 || 1 / e === 1 / t) || e !== e && t !== t;
  }
  var xt = typeof Object.is == "function" ? Object.is : ly;
  function uu(e, t) {
    if (xt(e, t)) return !0;
    if (typeof e != "object" || e === null || typeof t != "object" || t === null)
      return !1;
    var n = Object.keys(e), l = Object.keys(t);
    if (n.length !== l.length) return !1;
    for (l = 0; l < n.length; l++) {
      var u = n[l];
      if (!$o.call(t, u) || !xt(e[u], t[u]))
        return !1;
    }
    return !0;
  }
  function vr(e) {
    if (e = e || (typeof document < "u" ? document : void 0), typeof e > "u") return null;
    try {
      return e.activeElement || e.body;
    } catch {
      return e.body;
    }
  }
  function Ed(e) {
    for (; e && e.firstChild; ) e = e.firstChild;
    return e;
  }
  function xd(e, t) {
    var n = Ed(e);
    e = 0;
    for (var l; n; ) {
      if (n.nodeType === 3) {
        if (l = e + n.textContent.length, e <= t && l >= t)
          return { node: n, offset: t - e };
        e = l;
      }
      e: {
        for (; n; ) {
          if (n.nextSibling) {
            n = n.nextSibling;
            break e;
          }
          n = n.parentNode;
        }
        n = void 0;
      }
      n = Ed(n);
    }
  }
  function Rd(e, t) {
    return e && t ? e === t ? !0 : e && e.nodeType === 3 ? !1 : t && t.nodeType === 3 ? Rd(e, t.parentNode) : "contains" in e ? e.contains(t) : e.compareDocumentPosition ? !!(e.compareDocumentPosition(t) & 16) : !1 : !1;
  }
  function Td(e) {
    e = e != null && e.ownerDocument != null && e.ownerDocument.defaultView != null ? e.ownerDocument.defaultView : window;
    for (var t = vr(e.document); t instanceof e.HTMLIFrameElement; ) {
      try {
        var n = typeof t.contentWindow.location.href == "string";
      } catch {
        n = !1;
      }
      if (n) e = t.contentWindow;
      else break;
      t = vr(e.document);
    }
    return t;
  }
  function hr(e) {
    var t = e && e.nodeName && e.nodeName.toLowerCase();
    return t && (t === "input" && (e.type === "text" || e.type === "search" || e.type === "tel" || e.type === "url" || e.type === "password") || t === "textarea" || e.contentEditable === "true");
  }
  var ay = En && "documentMode" in document && 11 >= document.documentMode, aa = null, yr = null, iu = null, Sr = !1;
  function Dd(e, t, n) {
    var l = n.window === n ? n.document : n.nodeType === 9 ? n : n.ownerDocument;
    Sr || aa == null || aa !== vr(l) || (l = aa, "selectionStart" in l && hr(l) ? l = { start: l.selectionStart, end: l.selectionEnd } : (l = (l.ownerDocument && l.ownerDocument.defaultView || window).getSelection(), l = {
      anchorNode: l.anchorNode,
      anchorOffset: l.anchorOffset,
      focusNode: l.focusNode,
      focusOffset: l.focusOffset
    }), iu && uu(iu, l) || (iu = l, l = po(yr, "onSelect"), 0 < l.length && (t = new di(
      "onSelect",
      "select",
      null,
      t,
      n
    ), e.push({ event: t, listeners: l }), t.target = aa)));
  }
  function xl(e, t) {
    var n = {};
    return n[e.toLowerCase()] = t.toLowerCase(), n["Webkit" + e] = "webkit" + t, n["Moz" + e] = "moz" + t, n;
  }
  var ua = {
    animationend: xl("Animation", "AnimationEnd"),
    animationiteration: xl("Animation", "AnimationIteration"),
    animationstart: xl("Animation", "AnimationStart"),
    transitionrun: xl("Transition", "TransitionRun"),
    transitionstart: xl("Transition", "TransitionStart"),
    transitioncancel: xl("Transition", "TransitionCancel"),
    transitionend: xl("Transition", "TransitionEnd")
  }, _r = {}, Od = {};
  En && (Od = document.createElement("div").style, "AnimationEvent" in window || (delete ua.animationend.animation, delete ua.animationiteration.animation, delete ua.animationstart.animation), "TransitionEvent" in window || delete ua.transitionend.transition);
  function Rl(e) {
    if (_r[e]) return _r[e];
    if (!ua[e]) return e;
    var t = ua[e], n;
    for (n in t)
      if (t.hasOwnProperty(n) && n in Od)
        return _r[e] = t[n];
    return e;
  }
  var wd = Rl("animationend"), zd = Rl("animationiteration"), Md = Rl("animationstart"), uy = Rl("transitionrun"), iy = Rl("transitionstart"), oy = Rl("transitioncancel"), Ad = Rl("transitionend"), Nd = /* @__PURE__ */ new Map(), br = "abort auxClick beforeToggle cancel canPlay canPlayThrough click close contextMenu copy cut drag dragEnd dragEnter dragExit dragLeave dragOver dragStart drop durationChange emptied encrypted ended error fullscreenChange fullscreenError gotPointerCapture input invalid keyDown keyPress keyUp load loadedData loadedMetadata loadStart lostPointerCapture mouseDown mouseMove mouseOut mouseOver mouseUp paste pause play playing pointerCancel pointerDown pointerMove pointerOut pointerOver pointerUp progress rateChange reset resize seeked seeking stalled submit suspend timeUpdate touchCancel touchEnd touchStart volumeChange scroll toggle touchMove waiting wheel".split(
    " "
  );
  br.push("scrollEnd");
  function Qt(e, t) {
    Nd.set(e, t), El(t, [e]);
  }
  var ry = 0;
  function xn(e, t) {
    if (e.name != null && e.name !== "auto") return e.name;
    if (t.autoName !== null) return t.autoName;
    e = $t.identifierPrefix;
    var n = ry++;
    return e = "_" + e + "t_" + n.toString(32) + "_", t.autoName = e;
  }
  function jd(e) {
    if (e == null || typeof e == "string")
      return e;
    var t = null, n = Ra;
    if (n !== null)
      for (var l = 0; l < n.length; l++) {
        var u = e[n[l]];
        if (u != null) {
          if (u === "none") return "none";
          t = t == null ? u : t + (" " + u);
        }
      }
    return t ?? e.default;
  }
  function Rn(e, t) {
    return e = jd(e), t = jd(t), t == null ? e === "auto" ? null : e : t === "auto" ? null : t;
  }
  var pi = typeof reportError == "function" ? reportError : function(e) {
    if (typeof window == "object" && typeof window.ErrorEvent == "function") {
      var t = new window.ErrorEvent("error", {
        bubbles: !0,
        cancelable: !0,
        message: typeof e == "object" && e !== null && typeof e.message == "string" ? String(e.message) : String(e),
        error: e
      });
      if (!window.dispatchEvent(t)) return;
    } else if (typeof process == "object" && typeof process.emit == "function") {
      process.emit("uncaughtException", e);
      return;
    }
    console.error(e);
  }, jt = [], ia = 0, Cr = 0;
  function vi() {
    for (var e = ia, t = Cr = ia = 0; t < e; ) {
      var n = jt[t];
      jt[t++] = null;
      var l = jt[t];
      jt[t++] = null;
      var u = jt[t];
      jt[t++] = null;
      var i = jt[t];
      if (jt[t++] = null, l !== null && u !== null) {
        var f = l.pending;
        f === null ? u.next = u : (u.next = f.next, f.next = u), l.pending = u;
      }
      i !== 0 && Ud(n, u, i);
    }
  }
  function hi(e, t, n, l) {
    jt[ia++] = e, jt[ia++] = t, jt[ia++] = n, jt[ia++] = l, Cr |= l, e.lanes |= l, e = e.alternate, e !== null && (e.lanes |= l);
  }
  function Er(e, t, n, l) {
    return hi(e, t, n, l), yi(e);
  }
  function Tl(e, t) {
    return hi(e, null, null, t), yi(e);
  }
  function Ud(e, t, n) {
    e.lanes |= n;
    var l = e.alternate;
    l !== null && (l.lanes |= n);
    for (var u = !1, i = e.return; i !== null; )
      i.childLanes |= n, l = i.alternate, l !== null && (l.childLanes |= n), i.tag === 22 && (e = i.stateNode, e === null || e._visibility & 1 || (u = !0)), e = i, i = i.return;
    return e.tag === 3 ? (i = e.stateNode, u && t !== null && (u = 31 - Ct(n), e = i.hiddenUpdates, l = e[u], l === null ? e[u] = [t] : l.push(t), t.lane = n | 536870912), i) : null;
  }
  function yi(e) {
    if (50 < Ou)
      throw Ou = 0, oo = null, Error(c(185));
    for (var t = e.return; t !== null; )
      e = t, t = e.return;
    return e.tag === 3 ? e.stateNode : null;
  }
  var oa = {};
  function cy(e, t, n, l) {
    this.tag = e, this.key = n, this.sibling = this.child = this.return = this.stateNode = this.type = this.elementType = null, this.index = 0, this.refCleanup = this.ref = null, this.pendingProps = t, this.dependencies = this.memoizedState = this.updateQueue = this.memoizedProps = null, this.mode = l, this.subtreeFlags = this.flags = 0, this.deletions = null, this.childLanes = this.lanes = 0, this.alternate = null;
  }
  function mt(e, t, n, l) {
    return new cy(e, t, n, l);
  }
  function xr(e) {
    return e = e.prototype, !(!e || !e.isReactComponent);
  }
  function Tn(e, t) {
    var n = e.alternate;
    return n === null ? (n = mt(
      e.tag,
      t,
      e.key,
      e.mode
    ), n.elementType = e.elementType, n.type = e.type, n.stateNode = e.stateNode, n.alternate = e, e.alternate = n) : (n.pendingProps = t, n.type = e.type, n.flags = 0, n.subtreeFlags = 0, n.deletions = null), n.flags = e.flags & 1206910976, n.childLanes = e.childLanes, n.lanes = e.lanes, n.child = e.child, n.memoizedProps = e.memoizedProps, n.memoizedState = e.memoizedState, n.updateQueue = e.updateQueue, t = e.dependencies, n.dependencies = t === null ? null : { lanes: t.lanes, firstContext: t.firstContext }, n.sibling = e.sibling, n.index = e.index, n.ref = e.ref, n.refCleanup = e.refCleanup, n;
  }
  function Hd(e, t) {
    e.flags &= 1206910978;
    var n = e.alternate;
    return n === null ? (e.childLanes = 0, e.lanes = t, e.child = null, e.subtreeFlags = 0, e.memoizedProps = null, e.memoizedState = null, e.updateQueue = null, e.dependencies = null, e.stateNode = null) : (e.childLanes = n.childLanes, e.lanes = n.lanes, e.child = n.child, e.subtreeFlags = 0, e.deletions = null, e.memoizedProps = n.memoizedProps, e.memoizedState = n.memoizedState, e.updateQueue = n.updateQueue, e.type = n.type, t = n.dependencies, e.dependencies = t === null ? null : {
      lanes: t.lanes,
      firstContext: t.firstContext
    }), e;
  }
  function Si(e, t, n, l, u, i) {
    var f = 0;
    if (l = e, typeof l == "function") xr(l) && (f = 1);
    else if (typeof l == "string")
      f = VS(
        e,
        n,
        tn.current
      ) ? 26 : e === "html" || e === "head" || e === "body" ? 27 : 5;
    else
      e: switch (l) {
        case Xt:
          return e = mt(31, n, t, u), e.elementType = Xt, e.lanes = i, e;
        case _e:
          return Dl(n.children, u, i, t);
        case se:
          f = 8, u |= 24;
          break;
        case At:
          return e = mt(12, n, t, u | 2), e.elementType = At, e.lanes = i, e;
        case le:
          return e = mt(13, n, t, u), e.elementType = le, e.lanes = i, e;
        case ae:
          return e = mt(19, n, t, u), e.elementType = ae, e.lanes = i, e;
        case Sn:
        case x:
          return e = u | 32, e = mt(30, n, t, e), e.elementType = x, e.lanes = i, e.stateNode = {
            autoName: null,
            paired: null,
            clones: null,
            ref: null
          }, e;
        default:
          if (typeof l == "object" && l !== null)
            switch (l.$$typeof) {
              case qe:
                f = 10;
                break e;
              case Wt:
                f = 9;
                break e;
              case Z:
                f = 11;
                break e;
              case Me:
                f = 14;
                break e;
              case Re:
                f = 16, l = null;
                break e;
            }
          f = 29, n = Error(
            c(130, e === null ? "null" : typeof e, "")
          ), l = null;
      }
    return t = mt(f, n, t, u), t.elementType = e, t.type = l, t.lanes = i, t;
  }
  function Dl(e, t, n, l) {
    return e = mt(7, e, l, t), e.lanes = n, e;
  }
  function Rr(e, t, n) {
    return e = mt(6, e, null, t), e.lanes = n, e;
  }
  function Vd(e) {
    var t = mt(18, null, null, 0);
    return t.stateNode = e, t;
  }
  function Tr(e, t, n) {
    return t = mt(
      4,
      e.children !== null ? e.children : [],
      e.key,
      t
    ), t.lanes = n, t.stateNode = {
      containerInfo: e.containerInfo,
      pendingChildren: null,
      implementation: e.implementation
    }, t;
  }
  var Ld = /* @__PURE__ */ new WeakMap();
  function Ut(e, t) {
    if (typeof e == "object" && e !== null) {
      var n = Ld.get(e);
      return n !== void 0 ? n : (t = {
        value: e,
        source: t,
        stack: Af(t)
      }, Ld.set(e, t), t);
    }
    return {
      value: e,
      source: t,
      stack: Af(t)
    };
  }
  var ra = [], ca = 0, _i = null, ou = 0, Ht = [], Vt = 0, Zn = null, ln = 1, an = "";
  function Dn(e, t) {
    ra[ca++] = ou, ra[ca++] = _i, _i = e, ou = t;
  }
  function Bd(e, t, n) {
    Ht[Vt++] = ln, Ht[Vt++] = an, Ht[Vt++] = Zn, Zn = e;
    var l = ln;
    e = an;
    var u = 32 - Ct(l) - 1;
    l &= ~(1 << u), n += 1;
    var i = 32 - Ct(t) + u;
    if (30 < i) {
      var f = u - u % 5;
      i = (l & (1 << f) - 1).toString(32), l >>= f, u -= f, ln = 1 << 32 - Ct(t) + u | n << u | l, an = i + e;
    } else
      ln = 1 << i | n << u | l, an = e;
  }
  function bi(e) {
    e.return !== null && (Dn(e, 1), Bd(e, 1, 0));
  }
  function Dr(e) {
    for (; e === _i; )
      _i = ra[--ca], ra[ca] = null, ou = ra[--ca], ra[ca] = null;
    for (; e === Zn; )
      Zn = Ht[--Vt], Ht[Vt] = null, an = Ht[--Vt], Ht[Vt] = null, ln = Ht[--Vt], Ht[Vt] = null;
  }
  function Gd(e, t) {
    Ht[Vt++] = ln, Ht[Vt++] = an, Ht[Vt++] = Zn, ln = t.id, an = t.overflow, Zn = e;
  }
  var Je = null, je = null, ge = !1, Kn = null, Lt = !1, Or = Error(c(519));
  function $n(e) {
    var t = Error(
      c(
        418,
        1 < arguments.length && arguments[1] !== void 0 && arguments[1] ? "text" : "HTML",
        ""
      )
    );
    throw ru(Ut(t, e)), Or;
  }
  function qd(e) {
    var t = e.stateNode, n = e.type, l = e.memoizedProps;
    switch (t[et] = e, t[gt] = l, n) {
      case "dialog":
        pe("cancel", t), pe("close", t);
        break;
      case "iframe":
      case "object":
      case "embed":
        pe("load", t);
        break;
      case "video":
      case "audio":
        for (n = 0; n < zu.length; n++)
          pe(zu[n], t);
        break;
      case "source":
        pe("error", t);
        break;
      case "img":
      case "image":
      case "link":
        pe("error", t), pe("load", t);
        break;
      case "details":
        pe("toggle", t);
        break;
      case "input":
        pe("invalid", t), Wf(
          t,
          l.value,
          l.defaultValue,
          l.checked,
          l.defaultChecked,
          l.type,
          l.name,
          !0
        );
        break;
      case "select":
        pe("invalid", t);
        break;
      case "textarea":
        pe("invalid", t), td(t, l.value, l.defaultValue, l.children);
    }
    n = l.children, typeof n != "string" && typeof n != "number" && typeof n != "bigint" || t.textContent === "" + n || l.suppressHydrationWarning === !0 || rp(t.textContent, n) ? (l.popover != null && (pe("beforetoggle", t), pe("toggle", t)), l.onScroll != null && pe("scroll", t), l.onScrollEnd != null && pe("scrollend", t), l.onClick != null && (t.onclick = nn), t = !0) : t = !1, t || $n(e, !0);
  }
  function Ci(e) {
    for (Je = e.return; Je; )
      switch (Je.tag) {
        case 5:
        case 31:
        case 13:
          Lt = !1;
          return;
        case 27:
        case 3:
          Lt = !0;
          return;
        default:
          Je = Je.return;
      }
  }
  function sa(e) {
    if (e !== Je) return !1;
    if (!ge) return Ci(e), ge = !0, !1;
    var t = e.tag, n;
    if ((n = t !== 3 && t !== 27) && ((n = t === 5) && (n = e.type, n = !(n !== "form" && n !== "button") || as(e.type, e.memoizedProps)), n = !n), n && je && $n(e), Ci(e), t === 13) {
      if (e = e.memoizedState, e = e !== null ? e.dehydrated : null, !e) throw Error(c(317));
      je = Dp(e);
    } else if (t === 31) {
      if (e = e.memoizedState, e = e !== null ? e.dehydrated : null, !e) throw Error(c(317));
      je = Dp(e);
    } else
      t === 27 ? (t = je, sl(e.type) ? (e = gs, gs = null, je = e) : je = t) : je = Je ? Gt(e.stateNode.nextSibling) : null;
    return !0;
  }
  function Ol() {
    je = Je = null, ge = !1;
  }
  function wr() {
    var e = Kn;
    return e !== null && (ht === null ? ht = e : ht.push.apply(
      ht,
      e
    ), Kn = null), e;
  }
  function ru(e) {
    Kn === null ? Kn = [e] : Kn.push(e);
  }
  var zr = en(null), wl = null, On = null;
  function In(e, t, n) {
    Ne(zr, t._currentValue), t._currentValue = n;
  }
  function wn(e) {
    e._currentValue = zr.current, We(zr);
  }
  function Ei(e, t, n) {
    for (; e !== null; ) {
      var l = e.alternate;
      if ((e.childLanes & t) !== t ? (e.childLanes |= t, l !== null && (l.childLanes |= t)) : l !== null && (l.childLanes & t) !== t && (l.childLanes |= t), e === n) break;
      e = e.return;
    }
  }
  function Mr(e, t, n, l) {
    var u = e.child;
    for (u !== null && (u.return = e); u !== null; ) {
      var i = u.dependencies;
      if (i !== null) {
        var f = u.child;
        i = i.firstContext;
        e: for (; i !== null; ) {
          var g = i;
          i = u;
          for (var y = 0; y < t.length; y++)
            if (g.context === t[y]) {
              i.lanes |= n, g = i.alternate, g !== null && (g.lanes |= n), Ei(
                i.return,
                n,
                e
              ), l || (f = null);
              break e;
            }
          i = g.next;
        }
      } else if (u.tag === 18) {
        if (f = u.return, f === null) throw Error(c(341));
        f.lanes |= n, i = f.alternate, i !== null && (i.lanes |= n), Ei(f, n, e), f = null;
      } else
        u.tag === 13 && u.memoizedState !== null && u.memoizedState.dehydrated === null ? (u.lanes |= n, f = u.alternate, f !== null && (f.lanes |= n), Ei(
          u.return,
          n,
          e
        ), f = u.child, f = f !== null ? f.sibling : null) : f = u.child;
      if (f !== null) f.return = u;
      else
        for (f = u; f !== null; ) {
          if (f === e) {
            f = null;
            break;
          }
          if (u = f.sibling, u !== null) {
            u.return = f.return, f = u;
            break;
          }
          f = f.return;
        }
      u = f;
    }
  }
  function zl(e, t, n, l) {
    e = null;
    for (var u = t, i = !1; u !== null; ) {
      if (!i) {
        if ((u.flags & 524288) !== 0) i = !0;
        else if ((u.flags & 262144) !== 0) break;
      }
      if (u.tag === 10) {
        var f = u.alternate;
        if (f === null) throw Error(c(387));
        if (f = f.memoizedProps, f !== null) {
          var g = u.type;
          xt(u.pendingProps.value, f.value) || (e !== null ? e.push(g) : e = [g]);
        }
      } else if (u === Ju.current) {
        if (f = u.alternate, f === null) throw Error(c(387));
        f.memoizedState.memoizedState !== u.memoizedState.memoizedState && (e !== null ? e.push(Ua) : e = [Ua]);
      }
      u = u.return;
    }
    return e !== null && Mr(
      t,
      e,
      n,
      l
    ), t.flags |= 262144, e !== null;
  }
  function xi(e) {
    for (e = e.firstContext; e !== null; ) {
      if (!xt(
        e.context._currentValue,
        e.memoizedValue
      ))
        return !0;
      e = e.next;
    }
    return !1;
  }
  function Ml(e) {
    wl = e, On = null, e = e.dependencies, e !== null && (e.firstContext = null);
  }
  function tt(e) {
    return Yd(wl, e);
  }
  function Ri(e, t) {
    return wl === null && Ml(e), Yd(e, t);
  }
  function Yd(e, t) {
    var n = t._currentValue;
    if (t = { context: t, memoizedValue: n, next: null }, On === null) {
      if (e === null) throw Error(c(308));
      On = t, e.dependencies = { lanes: 0, firstContext: t }, e.flags |= 524288;
    } else On = On.next = t;
    return n;
  }
  var sy = typeof AbortController < "u" ? AbortController : function() {
    var e = [], t = this.signal = {
      aborted: !1,
      addEventListener: function(n, l) {
        e.push(l);
      }
    };
    this.abort = function() {
      t.aborted = !0, e.forEach(function(n) {
        return n();
      });
    };
  }, fy = a.unstable_scheduleCallback, dy = a.unstable_NormalPriority, Ye = {
    $$typeof: qe,
    Consumer: null,
    Provider: null,
    _currentValue: null,
    _currentValue2: null,
    _threadCount: 0
  };
  function Ar() {
    return {
      controller: new sy(),
      data: /* @__PURE__ */ new Map(),
      refCount: 0
    };
  }
  function cu(e) {
    e.refCount--, e.refCount === 0 && fy(dy, function() {
      e.controller.abort();
    });
  }
  function Xd(e, t) {
    if ((e.pendingLanes & 4194048) !== 0) {
      var n = e.transitionTypes;
      for (n === null && (n = e.transitionTypes = []), e = 0; e < t.length; e++) {
        var l = t[e];
        n.indexOf(l) === -1 && n.push(l);
      }
    }
  }
  var su = null;
  function gy(e) {
    var t = e.transitionTypes;
    return e.transitionTypes = null, t;
  }
  var fu = null, Nr = 0, Al = 0, fa = null;
  function my(e, t) {
    if (fu === null) {
      var n = fu = [];
      Nr = 0, Al = Ic(), fa = {
        status: "pending",
        value: void 0,
        then: function(l) {
          n.push(l);
        }
      };
    }
    return Nr++, t.then(Qd, Qd), t;
  }
  function Qd() {
    if (--Nr === 0 && (su = null, fu !== null)) {
      fa !== null && (fa.status = "fulfilled");
      var e = fu;
      fu = null, Al = 0, fa = null;
      for (var t = 0; t < e.length; t++) (0, e[t])();
    }
  }
  function py(e, t) {
    var n = [], l = {
      status: "pending",
      value: null,
      reason: null,
      then: function(u) {
        n.push(u);
      }
    };
    return e.then(
      function() {
        l.status = "fulfilled", l.value = t;
        for (var u = 0; u < n.length; u++) (0, n[u])(t);
      },
      function(u) {
        for (l.status = "rejected", l.reason = u, u = 0; u < n.length; u++)
          (0, n[u])(void 0);
      }
    ), l;
  }
  var Fd = J.S;
  J.S = function(e, t) {
    if (Vm = _t(), typeof t == "object" && t !== null && typeof t.then == "function" && my(e, t), su !== null)
      for (var n = wa; n !== null; )
        Xd(n, su), n = n.next;
    if (n = e.types, n !== null) {
      for (var l = wa; l !== null; )
        Xd(l, n), l = l.next;
      if (Al !== 0) {
        l = su, l === null && (l = su = []);
        for (var u = 0; u < n.length; u++) {
          var i = n[u];
          l.indexOf(i) === -1 && l.push(i);
        }
      }
    }
    Fd !== null && Fd(e, t);
  };
  var Nl = en(null);
  function jr() {
    var e = Nl.current;
    return e !== null ? e : Ae.pooledCache;
  }
  function Ti(e, t) {
    t === null ? Ne(Nl, Nl.current) : Ne(Nl, t.pool);
  }
  function Zd() {
    var e = jr();
    return e === null ? null : { parent: Ye._currentValue, pool: e };
  }
  var da = Error(c(460)), Ur = Error(c(474)), Di = Error(c(542)), Oi = { then: function() {
  } };
  function Kd(e) {
    return e = e.status, e === "fulfilled" || e === "rejected";
  }
  function $d(e, t, n) {
    switch (n = e[n], n === void 0 ? e.push(t) : n !== t && (t.then(nn, nn), t = n), t.status) {
      case "fulfilled":
        return t.value;
      case "rejected":
        throw e = t.reason, Jd(e), e === void 0 && !("reason" in t) ? Error(c(600)) : e;
      default:
        if (typeof t.status == "string") t.then(nn, nn);
        else {
          if (e = Ae, e !== null && 100 < e.shellSuspendCounter)
            throw Error(c(482));
          e = t, e.status = "pending", e.then(
            function(l) {
              if (t.status === "pending") {
                var u = t;
                u.status = "fulfilled", u.value = l;
              }
            },
            function(l) {
              if (t.status === "pending") {
                var u = t;
                u.status = "rejected", u.reason = l;
              }
            }
          );
        }
        switch (t.status) {
          case "fulfilled":
            return t.value;
          case "rejected":
            throw e = t.reason, Jd(e), e;
        }
        throw Ul = t, da;
    }
  }
  function jl(e) {
    try {
      var t = e._init;
      return t(e._payload);
    } catch (n) {
      throw n !== null && typeof n == "object" && typeof n.then == "function" ? (Ul = n, da) : n;
    }
  }
  var Ul = null;
  function Id() {
    if (Ul === null) throw Error(c(459));
    var e = Ul;
    return Ul = null, e;
  }
  function Jd(e) {
    if (e === da || e === Di)
      throw Error(c(483));
  }
  var ga = null, du = 0;
  function wi(e) {
    var t = du;
    return du += 1, ga === null && (ga = []), $d(ga, e, t);
  }
  function Jn(e, t) {
    t = t.props.ref, e.ref = t !== void 0 ? t : null;
  }
  function zi(e, t) {
    throw t.$$typeof === F ? Error(c(525)) : (e = Object.prototype.toString.call(t), Error(
      c(
        31,
        e === "[object Object]" ? "object with keys {" + Object.keys(t).join(", ") + "}" : e
      )
    ));
  }
  function Pd(e) {
    function t(T, C) {
      if (e) {
        var z = T.deletions;
        z === null ? (T.deletions = [C], T.flags |= 16) : z.push(C);
      }
    }
    function n(T, C) {
      if (!e) return null;
      for (; C !== null; )
        t(T, C), C = C.sibling;
      return null;
    }
    function l(T) {
      for (var C = /* @__PURE__ */ new Map(); T !== null; )
        T.key === null ? C.set(T.index, T) : C.set(T.key, T), T = T.sibling;
      return C;
    }
    function u(T, C) {
      return T = Tn(T, C), T.index = 0, T.sibling = null, T;
    }
    function i(T, C, z) {
      return T.index = z, e ? (z = T.alternate, z !== null ? (z = z.index, z < C ? (T.flags |= 2, C) : z) : (T.flags |= 134217730, C)) : (T.flags |= 1048576, C);
    }
    function f(T) {
      return e && T.alternate === null && (T.flags |= 134217730), T;
    }
    function g(T, C, z, U) {
      return C === null || C.tag !== 6 ? (C = Rr(z, T.mode, U), C.return = T, C) : (C = u(C, z), C.return = T, C);
    }
    function y(T, C, z, U) {
      var K = z.type;
      return K === _e ? (T = A(
        T,
        C,
        z.props.children,
        U,
        z.key
      ), Jn(T, z), T) : C !== null && (C.elementType === K || typeof K == "object" && K !== null && K.$$typeof === Re && jl(K) === C.type) ? (C = u(C, z.props), Jn(C, z), C.return = T, C) : (C = Si(
        z.type,
        z.key,
        z.props,
        null,
        T.mode,
        U
      ), Jn(C, z), C.return = T, C);
    }
    function D(T, C, z, U) {
      return C === null || C.tag !== 4 || C.stateNode.containerInfo !== z.containerInfo || C.stateNode.implementation !== z.implementation ? (C = Tr(z, T.mode, U), C.return = T, C) : (C = u(C, z.children || []), C.return = T, C);
    }
    function A(T, C, z, U, K) {
      return C === null || C.tag !== 7 ? (C = Dl(
        z,
        T.mode,
        U,
        K
      ), C.return = T, C) : (C = u(C, z), C.return = T, C);
    }
    function H(T, C, z) {
      if (typeof C == "string" && C !== "" || typeof C == "number" || typeof C == "bigint")
        return C = Rr(
          "" + C,
          T.mode,
          z
        ), C.return = T, C;
      if (typeof C == "object" && C !== null) {
        switch (C.$$typeof) {
          case P:
            return z = Si(
              C.type,
              C.key,
              C.props,
              null,
              T.mode,
              z
            ), Jn(z, C), z.return = T, z;
          case ce:
            return C = Tr(
              C,
              T.mode,
              z
            ), C.return = T, C;
          case Re:
            return C = jl(C), H(T, C, z);
        }
        if (Ee(C) || ee(C))
          return C = Dl(
            C,
            T.mode,
            z,
            null
          ), C.return = T, C;
        if (typeof C.then == "function")
          return H(T, wi(C), z);
        if (C.$$typeof === qe)
          return H(
            T,
            Ri(T, C),
            z
          );
        zi(T, C);
      }
      return null;
    }
    function R(T, C, z, U) {
      var K = C !== null ? C.key : null;
      if (typeof z == "string" && z !== "" || typeof z == "number" || typeof z == "bigint")
        return K !== null ? null : g(T, C, "" + z, U);
      if (typeof z == "object" && z !== null) {
        switch (z.$$typeof) {
          case P:
            return z.key === K ? y(T, C, z, U) : null;
          case ce:
            return z.key === K ? D(T, C, z, U) : null;
          case Re:
            return z = jl(z), R(T, C, z, U);
        }
        if (Ee(z) || ee(z))
          return K !== null ? null : A(T, C, z, U, null);
        if (typeof z.then == "function")
          return R(
            T,
            C,
            wi(z),
            U
          );
        if (z.$$typeof === qe)
          return R(
            T,
            C,
            Ri(T, z),
            U
          );
        zi(T, z);
      }
      return null;
    }
    function M(T, C, z, U, K) {
      if (typeof U == "string" && U !== "" || typeof U == "number" || typeof U == "bigint")
        return T = T.get(z) || null, g(C, T, "" + U, K);
      if (typeof U == "object" && U !== null) {
        switch (U.$$typeof) {
          case P:
            return T = T.get(
              U.key === null ? z : U.key
            ) || null, y(C, T, U, K);
          case ce:
            return T = T.get(
              U.key === null ? z : U.key
            ) || null, D(C, T, U, K);
          case Re:
            return U = jl(U), M(
              T,
              C,
              z,
              U,
              K
            );
        }
        if (Ee(U) || ee(U))
          return T = T.get(z) || null, A(C, T, U, K, null);
        if (typeof U.then == "function")
          return M(
            T,
            C,
            z,
            wi(U),
            K
          );
        if (U.$$typeof === qe)
          return M(
            T,
            C,
            z,
            Ri(C, U),
            K
          );
        zi(C, U);
      }
      return null;
    }
    function Y(T, C, z, U) {
      for (var K = null, he = null, k = C, ne = C = 0, Fe = null; k !== null && ne < z.length; ne++) {
        k.index > ne ? (Fe = k, k = null) : Fe = k.sibling;
        var ye = R(
          T,
          k,
          z[ne],
          U
        );
        if (ye === null) {
          k === null && (k = Fe);
          break;
        }
        e && k && ye.alternate === null && t(T, k), C = i(ye, C, ne), he === null ? K = ye : he.sibling = ye, he = ye, k = Fe;
      }
      if (ne === z.length)
        return n(T, k), ge && Dn(T, ne), K;
      if (k === null) {
        for (; ne < z.length; ne++)
          k = H(T, z[ne], U), k !== null && (C = i(
            k,
            C,
            ne
          ), he === null ? K = k : he.sibling = k, he = k);
        return ge && Dn(T, ne), K;
      }
      for (k = l(k); ne < z.length; ne++)
        Fe = M(
          k,
          T,
          ne,
          z[ne],
          U
        ), Fe !== null && (e && (ye = Fe.alternate, ye !== null && k.delete(ye.key === null ? ne : ye.key)), C = i(
          Fe,
          C,
          ne
        ), he === null ? K = Fe : he.sibling = Fe, he = Fe);
      return e && k.forEach(function(pl) {
        return t(T, pl);
      }), ge && Dn(T, ne), K;
    }
    function I(T, C, z, U) {
      if (z == null) throw Error(c(151));
      for (var K = null, he = null, k = C, ne = C = 0, Fe = null, ye = z.next(); k !== null && !ye.done; ne++, ye = z.next()) {
        k.index > ne ? (Fe = k, k = null) : Fe = k.sibling;
        var pl = R(T, k, ye.value, U);
        if (pl === null) {
          k === null && (k = Fe);
          break;
        }
        e && k && pl.alternate === null && t(T, k), C = i(pl, C, ne), he === null ? K = pl : he.sibling = pl, he = pl, k = Fe;
      }
      if (ye.done)
        return n(T, k), ge && Dn(T, ne), K;
      if (k === null) {
        for (; !ye.done; ne++, ye = z.next())
          ye = H(T, ye.value, U), ye !== null && (C = i(ye, C, ne), he === null ? K = ye : he.sibling = ye, he = ye);
        return ge && Dn(T, ne), K;
      }
      for (k = l(k); !ye.done; ne++, ye = z.next())
        ye = M(k, T, ne, ye.value, U), ye !== null && (e && (Fe = ye.alternate, Fe !== null && k.delete(
          Fe.key === null ? ne : Fe.key
        )), C = i(ye, C, ne), he === null ? K = ye : he.sibling = ye, he = ye);
      return e && k.forEach(function(IS) {
        return t(T, IS);
      }), ge && Dn(T, ne), K;
    }
    function de(T, C, z, U) {
      if (typeof z == "object" && z !== null && z.type === _e && z.key === null && z.props.ref === void 0 && (z = z.props.children), typeof z == "object" && z !== null) {
        switch (z.$$typeof) {
          case P:
            e: {
              for (var K = z.key; C !== null; ) {
                if (C.key === K) {
                  if (K = z.type, K === _e) {
                    if (C.tag === 7) {
                      n(
                        T,
                        C.sibling
                      ), U = u(
                        C,
                        z.props.children
                      ), Jn(U, z), U.return = T, T = U;
                      break e;
                    }
                  } else if (C.elementType === K || typeof K == "object" && K !== null && K.$$typeof === Re && jl(K) === C.type) {
                    n(
                      T,
                      C.sibling
                    ), U = u(C, z.props), Jn(U, z), U.return = T, T = U;
                    break e;
                  }
                  n(T, C);
                  break;
                } else t(T, C);
                C = C.sibling;
              }
              z.type === _e ? (U = Dl(
                z.props.children,
                T.mode,
                U,
                z.key
              ), Jn(U, z), U.return = T, T = U) : (U = Si(
                z.type,
                z.key,
                z.props,
                null,
                T.mode,
                U
              ), Jn(U, z), U.return = T, T = U);
            }
            return f(T);
          case ce:
            e: {
              for (K = z.key; C !== null; ) {
                if (C.key === K)
                  if (C.tag === 4 && C.stateNode.containerInfo === z.containerInfo && C.stateNode.implementation === z.implementation) {
                    n(
                      T,
                      C.sibling
                    ), U = u(C, z.children || []), U.return = T, T = U;
                    break e;
                  } else {
                    n(T, C);
                    break;
                  }
                else t(T, C);
                C = C.sibling;
              }
              U = Tr(z, T.mode, U), U.return = T, T = U;
            }
            return f(T);
          case Re:
            return z = jl(z), de(
              T,
              C,
              z,
              U
            );
        }
        if (Ee(z))
          return Y(
            T,
            C,
            z,
            U
          );
        if (ee(z)) {
          if (K = ee(z), typeof K != "function") throw Error(c(150));
          return z = K.call(z), I(
            T,
            C,
            z,
            U
          );
        }
        if (typeof z.then == "function")
          return de(
            T,
            C,
            wi(z),
            U
          );
        if (z.$$typeof === qe)
          return de(
            T,
            C,
            Ri(T, z),
            U
          );
        zi(T, z);
      }
      return typeof z == "string" && z !== "" || typeof z == "number" || typeof z == "bigint" ? (z = "" + z, C !== null && C.tag === 6 ? (n(T, C.sibling), U = u(C, z), U.return = T, T = U) : (n(T, C), U = Rr(z, T.mode, U), U.return = T, T = U), f(T)) : n(T, C);
    }
    return function(T, C, z, U) {
      try {
        du = 0;
        var K = de(
          T,
          C,
          z,
          U
        );
        return ga = null, K;
      } catch (k) {
        if (k === da || k === Di) throw k;
        var he = mt(29, k, null, T.mode);
        return he.lanes = U, he.return = T, he;
      } finally {
      }
    };
  }
  var Hl = Pd(!0), kd = Pd(!1), Pn = !1;
  function Hr(e) {
    e.updateQueue = {
      baseState: e.memoizedState,
      firstBaseUpdate: null,
      lastBaseUpdate: null,
      shared: { pending: null, lanes: 0, hiddenCallbacks: null },
      callbacks: null
    };
  }
  function Vr(e, t) {
    e = e.updateQueue, t.updateQueue === e && (t.updateQueue = {
      baseState: e.baseState,
      firstBaseUpdate: e.firstBaseUpdate,
      lastBaseUpdate: e.lastBaseUpdate,
      shared: e.shared,
      callbacks: null
    });
  }
  function kn(e) {
    return { lane: e, tag: 0, payload: null, callback: null, next: null };
  }
  function Wn(e, t, n) {
    var l = e.updateQueue;
    if (l === null) return null;
    if (l = l.shared, (xe & 2) !== 0) {
      var u = l.pending;
      return u === null ? t.next = t : (t.next = u.next, u.next = t), l.pending = t, t = yi(e), Ud(e, null, n), t;
    }
    return hi(e, l, t, n), yi(e);
  }
  function gu(e, t, n) {
    if (t = t.updateQueue, t !== null && (t = t.shared, (n & 4194048) !== 0)) {
      var l = t.lanes;
      l &= e.pendingLanes, n |= l, t.lanes = n, Bf(e, n);
    }
  }
  function Lr(e, t) {
    var n = e.updateQueue, l = e.alternate;
    if (l !== null && (l = l.updateQueue, n === l)) {
      var u = null, i = null;
      if (n = n.firstBaseUpdate, n !== null) {
        do {
          var f = {
            lane: n.lane,
            tag: n.tag,
            payload: n.payload,
            callback: null,
            next: null
          };
          i === null ? u = i = f : i = i.next = f, n = n.next;
        } while (n !== null);
        i === null ? u = i = t : i = i.next = t;
      } else u = i = t;
      n = {
        baseState: l.baseState,
        firstBaseUpdate: u,
        lastBaseUpdate: i,
        shared: l.shared,
        callbacks: l.callbacks
      }, e.updateQueue = n;
      return;
    }
    e = n.lastBaseUpdate, e === null ? n.firstBaseUpdate = t : e.next = t, n.lastBaseUpdate = t;
  }
  var Br = !1;
  function mu() {
    if (Br) {
      var e = fa;
      if (e !== null) throw e;
    }
  }
  function pu(e, t, n, l) {
    Br = !1;
    var u = e.updateQueue;
    Pn = !1;
    var i = u.firstBaseUpdate, f = u.lastBaseUpdate, g = u.shared.pending;
    if (g !== null) {
      u.shared.pending = null;
      var y = g, D = y.next;
      y.next = null, f === null ? i = D : f.next = D, f = y;
      var A = e.alternate;
      A !== null && (A = A.updateQueue, g = A.lastBaseUpdate, g !== f && (g === null ? A.firstBaseUpdate = D : g.next = D, A.lastBaseUpdate = y));
    }
    if (i !== null) {
      var H = u.baseState;
      f = 0, A = D = y = null, g = i;
      do {
        var R = g.lane & -536870913, M = R !== g.lane;
        if (M ? (ve & R) === R : (l & R) === R) {
          R !== 0 && R === Al && (Br = !0), A !== null && (A = A.next = {
            lane: 0,
            tag: g.tag,
            payload: g.payload,
            callback: null,
            next: null
          });
          e: {
            var Y = e, I = g;
            R = t;
            var de = n;
            switch (I.tag) {
              case 1:
                if (Y = I.payload, typeof Y == "function") {
                  H = Y.call(de, H, R);
                  break e;
                }
                H = Y;
                break e;
              case 3:
                Y.flags = Y.flags & -65537 | 128;
              case 0:
                if (Y = I.payload, R = typeof Y == "function" ? Y.call(de, H, R) : Y, R == null) break e;
                H = q({}, H, R);
                break e;
              case 2:
                Pn = !0;
            }
          }
          R = g.callback, R !== null && (e.flags |= 64, M && (e.flags |= 8192), M = u.callbacks, M === null ? u.callbacks = [R] : M.push(R));
        } else
          M = {
            lane: R,
            tag: g.tag,
            payload: g.payload,
            callback: g.callback,
            next: null
          }, A === null ? (D = A = M, y = H) : A = A.next = M, f |= R;
        if (g = g.next, g === null) {
          if (g = u.shared.pending, g === null)
            break;
          M = g, g = M.next, M.next = null, u.lastBaseUpdate = M, u.shared.pending = null;
        }
      } while (!0);
      A === null && (y = H), u.baseState = y, u.firstBaseUpdate = D, u.lastBaseUpdate = A, i === null && (u.shared.lanes = 0), il |= f, e.lanes = f, e.memoizedState = H;
    }
  }
  function Wd(e, t) {
    if (typeof e != "function")
      throw Error(c(191, e));
    e.call(t);
  }
  function eg(e, t) {
    var n = e.callbacks;
    if (n !== null)
      for (e.callbacks = null, e = 0; e < n.length; e++)
        Wd(n[e], t);
  }
  var el = en(null), Mi = en(0);
  function tg(e, t) {
    e = jn, Ne(Mi, e), Ne(el, t), jn = e | t.baseLanes;
  }
  function Gr() {
    Ne(Mi, jn), Ne(el, el.current);
  }
  function qr() {
    jn = Mi.current, We(el), We(Mi);
  }
  var nt = en(null), ot = null;
  function tl(e) {
    var t = e.alternate;
    Ne(lt, lt.current & 1), Ne(nt, e), ot === null && (t === null || el.current !== null || t.memoizedState !== null) && (ot = e);
  }
  function Yr(e) {
    Ne(lt, lt.current), Ne(nt, e), ot === null && (ot = e);
  }
  function ng(e) {
    e.tag === 22 ? (Ne(lt, lt.current), Ne(nt, e), ot === null && (ot = e)) : nl();
  }
  function nl() {
    Ne(lt, lt.current), Ne(nt, nt.current);
  }
  function Rt(e) {
    We(nt), ot === e && (ot = null), We(lt);
  }
  var lt = en(0);
  function vu(e, t) {
    Ne(nt, nt.current), Ne(lt, t);
  }
  function Xr(e) {
    We(lt), We(nt), ot === e && (ot = null);
  }
  function Ai(e) {
    for (var t = e; t !== null; ) {
      if (t.tag === 13) {
        var n = t.memoizedState;
        if (n !== null && (n = n.dehydrated, n === null || fs(n) || ds(n)))
          return t;
      } else if (t.tag === 19 && t.memoizedProps.revealOrder !== "independent") {
        if ((t.flags & 128) !== 0) return t;
      } else if (t.child !== null) {
        t.child.return = t, t = t.child;
        continue;
      }
      if (t === e) break;
      for (; t.sibling === null; ) {
        if (t.return === null || t.return === e) return null;
        t = t.return;
      }
      t.sibling.return = t.return, t = t.sibling;
    }
    return null;
  }
  var zn = 0, fe = null, ze = null, Xe = null, Ni = !1, ma = !1, Vl = !1, ji = 0, hu = 0, pa = null, vy = 0;
  function Le() {
    throw Error(c(321));
  }
  function Qr(e, t) {
    if (t === null) return !1;
    for (var n = 0; n < t.length && n < e.length; n++)
      if (!xt(e[n], t[n])) return !1;
    return !0;
  }
  function Fr(e, t, n, l, u, i) {
    return zn = i, fe = t, t.memoizedState = null, t.updateQueue = null, t.lanes = 0, J.H = e === null || e.memoizedState === null ? Bg : Gg, Vl = !1, i = n(l, u), Vl = !1, ma && (i = ag(
      t,
      n,
      l,
      u
    )), lg(e), i;
  }
  function lg(e) {
    J.H = qi;
    var t = ze !== null && ze.next !== null;
    if (zn = 0, Xe = ze = fe = null, Ni = !1, hu = 0, pa = null, t) throw Error(c(300));
    e === null || Qe || (e = e.dependencies, e !== null && xi(e) && (Qe = !0));
  }
  function ag(e, t, n, l) {
    fe = e;
    var u = 0;
    do {
      if (ma && (pa = null), hu = 0, ma = !1, 25 <= u) throw Error(c(301));
      if (u += 1, Xe = ze = null, e.updateQueue != null) {
        var i = e.updateQueue;
        i.lastEffect = null, i.events = null, i.stores = null, i.memoCache != null && (i.memoCache.index = 0);
      }
      J.H = xy, i = t(n, l);
    } while (ma);
    return i;
  }
  function hy() {
    var e = J.H, t = e.useState()[0];
    return t = typeof t.then == "function" ? yu(t) : t, e = e.useState()[0], (ze !== null ? ze.memoizedState : null) !== e && (fe.flags |= 1024), t;
  }
  function Zr() {
    var e = ji !== 0;
    return ji = 0, e;
  }
  function Kr(e, t, n) {
    t.updateQueue = e.updateQueue, t.flags &= -2053, e.lanes &= ~n;
  }
  function $r(e) {
    if (Ni) {
      for (e = e.memoizedState; e !== null; ) {
        var t = e.queue;
        t !== null && (t.pending = null), e = e.next;
      }
      Ni = !1;
    }
    zn = 0, Xe = ze = fe = null, ma = !1, hu = ji = 0, pa = null;
  }
  function st() {
    var e = {
      memoizedState: null,
      baseState: null,
      baseQueue: null,
      queue: null,
      next: null
    };
    return Xe === null ? fe.memoizedState = Xe = e : Xe = Xe.next = e, Xe;
  }
  function Ge() {
    if (ze === null) {
      var e = fe.alternate;
      e = e !== null ? e.memoizedState : null;
    } else e = ze.next;
    var t = Xe === null ? fe.memoizedState : Xe.next;
    if (t !== null)
      Xe = t, ze = e;
    else {
      if (e === null)
        throw fe.alternate === null ? Error(c(467)) : Error(c(310));
      ze = e, e = {
        memoizedState: ze.memoizedState,
        baseState: ze.baseState,
        baseQueue: ze.baseQueue,
        queue: ze.queue,
        next: null
      }, Xe === null ? fe.memoizedState = Xe = e : Xe = Xe.next = e;
    }
    return Xe;
  }
  function Ui() {
    return { lastEffect: null, events: null, stores: null, memoCache: null };
  }
  function yu(e) {
    var t = hu;
    return hu += 1, pa === null && (pa = []), e = $d(pa, e, t), t = fe, (Xe === null ? t.memoizedState : Xe.next) === null && (t = t.alternate, J.H = t === null || t.memoizedState === null ? Bg : Gg), e;
  }
  function Hi(e) {
    if (e !== null && typeof e == "object") {
      if (typeof e.then == "function") return yu(e);
      if (e.$$typeof === G) return;
      if (e.$$typeof === qe) return tt(e);
    }
    throw Error(c(438, String(e)));
  }
  function Ir(e) {
    var t = null, n = fe.updateQueue;
    if (n !== null && (t = n.memoCache), t == null) {
      var l = fe.alternate;
      l !== null && (l = l.updateQueue, l !== null && (l = l.memoCache, l != null && (t = {
        data: l.data.map(function(u) {
          return u.slice();
        }),
        index: 0
      })));
    }
    if (t == null && (t = { data: [], index: 0 }), n === null && (n = Ui(), fe.updateQueue = n), n.memoCache = t, n = t.data[t.index], n === void 0)
      for (n = t.data[t.index] = Array(e), l = 0; l < e; l++)
        n[l] = _l;
    return t.index++, n;
  }
  function Mn(e, t) {
    return typeof t == "function" ? t(e) : t;
  }
  function Vi(e) {
    var t = Ge();
    return Jr(t, ze, e);
  }
  function Jr(e, t, n) {
    var l = e.queue;
    if (l === null) throw Error(c(311));
    l.lastRenderedReducer = n;
    var u = e.baseQueue, i = l.pending;
    if (i !== null) {
      if (u !== null) {
        var f = u.next;
        u.next = i.next, i.next = f;
      }
      t.baseQueue = u = i, l.pending = null;
    }
    if (i = e.baseState, u === null) e.memoizedState = i;
    else {
      t = u.next;
      var g = f = null, y = null, D = t, A = !1;
      do {
        var H = D.lane & -536870913;
        if (H !== D.lane ? (ve & H) === H : (zn & H) === H) {
          var R = D.revertLane;
          if (R === 0)
            y !== null && (y = y.next = {
              lane: 0,
              revertLane: 0,
              gesture: null,
              action: D.action,
              hasEagerState: D.hasEagerState,
              eagerState: D.eagerState,
              next: null
            }), H === Al && (A = !0);
          else if ((zn & R) === R) {
            D = D.next, R === Al && (A = !0);
            continue;
          } else
            H = {
              lane: 0,
              revertLane: D.revertLane,
              gesture: null,
              action: D.action,
              hasEagerState: D.hasEagerState,
              eagerState: D.eagerState,
              next: null
            }, y === null ? (g = y = H, f = i) : y = y.next = H, fe.lanes |= R, il |= R;
          H = D.action, Vl && n(i, H), i = D.hasEagerState ? D.eagerState : n(i, H);
        } else
          R = {
            lane: H,
            revertLane: D.revertLane,
            gesture: D.gesture,
            action: D.action,
            hasEagerState: D.hasEagerState,
            eagerState: D.eagerState,
            next: null
          }, y === null ? (g = y = R, f = i) : y = y.next = R, fe.lanes |= H, il |= H;
        D = D.next;
      } while (D !== null && D !== t);
      if (y === null ? f = i : y.next = g, !xt(i, e.memoizedState) && (Qe = !0, A && (n = fa, n !== null)))
        throw n;
      e.memoizedState = i, e.baseState = f, e.baseQueue = y, l.lastRenderedState = i;
    }
    return u === null && (l.lanes = 0), [e.memoizedState, l.dispatch];
  }
  function Pr(e) {
    var t = Ge(), n = t.queue;
    if (n === null) throw Error(c(311));
    n.lastRenderedReducer = e;
    var l = n.dispatch, u = n.pending, i = t.memoizedState;
    if (u !== null) {
      n.pending = null;
      var f = u = u.next;
      do
        i = e(i, f.action), f = f.next;
      while (f !== u);
      xt(i, t.memoizedState) || (Qe = !0), t.memoizedState = i, t.baseQueue === null && (t.baseState = i), n.lastRenderedState = i;
    }
    return [i, l];
  }
  function ug(e, t, n) {
    var l = fe, u = Ge(), i = ge;
    if (i) {
      if (n === void 0) throw Error(c(407));
      n = n();
    } else n = t();
    var f = !xt(
      (ze || u).memoizedState,
      n
    );
    if (f && (u.memoizedState = n, Qe = !0), u = u.queue, ec(rg.bind(null, l, u, e), [
      e
    ]), e = u.getSnapshot !== t || f || Xe !== null && (Xe.memoizedState.tag & 1) !== 0, va(
      e ? 9 : 8,
      { destroy: void 0 },
      og.bind(null, l, u, n, t),
      null
    ), e) {
      if (l.flags |= 2048, Ae === null) throw Error(c(349));
      i || (zn & 127) !== 0 || ig(l, t, n);
    }
    return n;
  }
  function ig(e, t, n) {
    e.flags |= 16384, e = { getSnapshot: t, value: n }, t = fe.updateQueue, t === null ? (t = Ui(), fe.updateQueue = t, t.stores = [e]) : (n = t.stores, n === null ? t.stores = [e] : n.push(e));
  }
  function og(e, t, n, l) {
    t.value = n, t.getSnapshot = l, cg(t) && sg(e);
  }
  function rg(e, t, n) {
    return n(function() {
      cg(t) && sg(e);
    });
  }
  function cg(e) {
    var t = e.getSnapshot;
    e = e.value;
    try {
      var n = t();
      return !xt(e, n);
    } catch {
      return !0;
    }
  }
  function sg(e) {
    var t = Tl(e, 2);
    t !== null && yt(t, e, 2);
  }
  function kr(e) {
    var t = st();
    if (typeof e == "function") {
      var n = e;
      if (e = n(), Vl) {
        Xn(!0);
        try {
          n();
        } finally {
          Xn(!1);
        }
      }
    }
    return t.memoizedState = t.baseState = e, t.queue = {
      pending: null,
      lanes: 0,
      dispatch: null,
      lastRenderedReducer: Mn,
      lastRenderedState: e
    }, t;
  }
  function fg(e, t, n, l) {
    return e.baseState = n, Jr(
      e,
      ze,
      typeof l == "function" ? l : Mn
    );
  }
  function yy(e, t, n, l, u) {
    if (Gi(e)) throw Error(c(485));
    if (e = t.action, e !== null) {
      var i = {
        payload: u,
        action: e,
        next: null,
        isTransition: !0,
        status: "pending",
        value: null,
        reason: null,
        listeners: [],
        then: function(f) {
          i.listeners.push(f);
        }
      };
      J.T !== null ? n(!0) : i.isTransition = !1, l(i), n = t.pending, n === null ? (i.next = t.pending = i, dg(t, i)) : (i.next = n.next, t.pending = n.next = i);
    }
  }
  function dg(e, t) {
    var n = t.action, l = t.payload, u = e.state;
    if (t.isTransition) {
      var i = J.T, f = {};
      f.types = i !== null ? i.types : null, J.T = f;
      try {
        var g = n(u, l), y = J.S;
        y !== null && y(f, g), gg(e, t, g);
      } catch (D) {
        Wr(e, t, D);
      } finally {
        i !== null && f.types !== null && (i.types = f.types), J.T = i;
      }
    } else
      try {
        i = n(u, l), gg(e, t, i);
      } catch (D) {
        Wr(e, t, D);
      }
  }
  function gg(e, t, n) {
    n !== null && typeof n == "object" && typeof n.then == "function" ? n.then(
      function(l) {
        mg(e, t, l);
      },
      function(l) {
        return Wr(e, t, l);
      }
    ) : mg(e, t, n);
  }
  function mg(e, t, n) {
    t.status = "fulfilled", t.value = n, pg(t), e.state = n, t = e.pending, t !== null && (n = t.next, n === t ? e.pending = null : (n = n.next, t.next = n, dg(e, n)));
  }
  function Wr(e, t, n) {
    var l = e.pending;
    if (e.pending = null, l !== null) {
      l = l.next;
      do
        t.status = "rejected", t.reason = n, pg(t), t = t.next;
      while (t !== l);
    }
    e.action = null;
  }
  function pg(e) {
    e = e.listeners;
    for (var t = 0; t < e.length; t++) (0, e[t])();
  }
  function vg(e, t) {
    return t;
  }
  function hg(e, t) {
    if (ge) {
      var n = Ae.formState;
      if (n !== null) {
        e: {
          var l = fe;
          if (ge) {
            if (je) {
              t: {
                for (var u = je, i = Lt; u.nodeType !== 8; ) {
                  if (!i) {
                    u = null;
                    break t;
                  }
                  if (u = Gt(
                    u.nextSibling
                  ), u === null) {
                    u = null;
                    break t;
                  }
                }
                i = u.data, u = i === "F!" || i === "F" ? u : null;
              }
              if (u) {
                je = Gt(
                  u.nextSibling
                ), l = u.data === "F!";
                break e;
              }
            }
            $n(l);
          }
          l = !1;
        }
        l && (t = n[0]);
      }
    }
    return n = st(), n.memoizedState = n.baseState = t, l = {
      pending: null,
      lanes: 0,
      dispatch: null,
      lastRenderedReducer: vg,
      lastRenderedState: t
    }, n.queue = l, n = Hg.bind(
      null,
      fe,
      l
    ), l.dispatch = n, l = kr(!1), i = uc.bind(
      null,
      fe,
      !1,
      l.queue
    ), l = st(), u = {
      state: t,
      dispatch: null,
      action: e,
      pending: null
    }, l.queue = u, n = yy.bind(
      null,
      fe,
      u,
      i,
      n
    ), u.dispatch = n, l.memoizedState = e, [t, n, !1];
  }
  function yg(e) {
    var t = Ge();
    return Sg(t, ze, e);
  }
  function Sg(e, t, n) {
    if (t = Jr(
      e,
      t,
      vg
    )[0], e = Vi(Mn)[0], typeof t == "object" && t !== null && typeof t.then == "function")
      try {
        var l = yu(t);
      } catch (f) {
        throw f === da ? Di : f;
      }
    else l = t;
    t = Ge();
    var u = t.queue, i = u.dispatch;
    return n !== t.memoizedState && (fe.flags |= 2048, va(
      9,
      { destroy: void 0 },
      Sy.bind(null, u, n),
      null
    )), [l, i, e];
  }
  function Sy(e, t) {
    e.action = t;
  }
  function _g(e) {
    var t = Ge(), n = ze;
    if (n !== null)
      return Sg(t, n, e);
    Ge(), t = t.memoizedState, n = Ge();
    var l = n.queue.dispatch;
    return n.memoizedState = e, [t, l, !1];
  }
  function va(e, t, n, l) {
    return e = { tag: e, create: n, deps: l, inst: t, next: null }, t = fe.updateQueue, t === null && (t = Ui(), fe.updateQueue = t), n = t.lastEffect, n === null ? t.lastEffect = e.next = e : (l = n.next, n.next = e, e.next = l, t.lastEffect = e), e;
  }
  function bg() {
    return Ge().memoizedState;
  }
  function Li(e, t, n, l) {
    var u = st();
    fe.flags |= e, u.memoizedState = va(
      1 | t,
      { destroy: void 0 },
      n,
      l === void 0 ? null : l
    );
  }
  function Bi(e, t, n, l) {
    var u = Ge();
    l = l === void 0 ? null : l;
    var i = u.memoizedState.inst;
    ze !== null && l !== null && Qr(l, ze.memoizedState.deps) ? u.memoizedState = va(t, i, n, l) : (fe.flags |= e, u.memoizedState = va(
      1 | t,
      i,
      n,
      l
    ));
  }
  function Cg(e, t) {
    Li(8390656, 8, e, t);
  }
  function ec(e, t) {
    Bi(2048, 8, e, t);
  }
  function _y(e) {
    fe.flags |= 4;
    var t = fe.updateQueue;
    if (t === null)
      t = Ui(), fe.updateQueue = t, t.events = [e];
    else {
      var n = t.events;
      n === null ? t.events = [e] : n.push(e);
    }
  }
  function Eg(e) {
    var t = Ge().memoizedState;
    return _y({ ref: t, nextImpl: e }), function() {
      if ((xe & 2) !== 0) throw Error(c(440));
      return t.impl.apply(void 0, arguments);
    };
  }
  function xg(e, t) {
    return Bi(4, 2, e, t);
  }
  function Rg(e, t) {
    return Bi(4, 4, e, t);
  }
  function Tg(e, t) {
    if (typeof t == "function") {
      e = e();
      var n = t(e);
      return function() {
        typeof n == "function" ? n() : t(null);
      };
    }
    if (t != null)
      return e = e(), t.current = e, function() {
        t.current = null;
      };
  }
  function Dg(e, t, n) {
    n = n != null ? n.concat([e]) : null, Bi(4, 4, Tg.bind(null, t, e), n);
  }
  function tc() {
  }
  function Og(e, t) {
    var n = Ge();
    t = t === void 0 ? null : t;
    var l = n.memoizedState;
    return t !== null && Qr(t, l[1]) ? l[0] : (n.memoizedState = [e, t], e);
  }
  function wg(e, t) {
    var n = Ge();
    t = t === void 0 ? null : t;
    var l = n.memoizedState;
    if (t !== null && Qr(t, l[1]))
      return l[0];
    if (l = e(), Vl) {
      Xn(!0);
      try {
        e();
      } finally {
        Xn(!1);
      }
    }
    return n.memoizedState = [l, t], l;
  }
  function nc(e, t, n) {
    return n === void 0 || (zn & 1073741824) !== 0 && (ve & 261930) === 0 ? e.memoizedState = t : (e.memoizedState = n, e = Bm(), fe.lanes |= e, il |= e, n);
  }
  function zg(e, t, n, l) {
    return xt(n, t) ? n : el.current !== null ? (e = nc(e, n, l), xt(e, t) || (Qe = !0), e) : (zn & 106) === 0 || (zn & 1073741824) !== 0 && (ve & 261930) === 0 ? (Qe = !0, e.memoizedState = n) : (e = Bm(), fe.lanes |= e, il |= e, t);
  }
  function Mg(e, t, n, l, u) {
    var i = oe.p;
    oe.p = i !== 0 && 8 > i ? i : 8;
    var f = J.T, g = {};
    g.types = f !== null ? f.types : null, J.T = g, uc(e, !1, t, n);
    try {
      var y = u(), D = J.S;
      if (D !== null && D(g, y), y !== null && typeof y == "object" && typeof y.then == "function") {
        var A = py(
          y,
          l
        );
        Su(
          e,
          t,
          A,
          wt(e)
        );
      } else
        Su(
          e,
          t,
          l,
          wt(e)
        );
    } catch (H) {
      Su(
        e,
        t,
        { then: function() {
        }, status: "rejected", reason: H },
        wt()
      );
    } finally {
      oe.p = i, f !== null && g.types !== null && (f.types = g.types), J.T = f;
    }
  }
  function by() {
  }
  function lc(e, t, n, l) {
    if (e.tag !== 5) throw Error(c(476));
    var u = Ag(e).queue;
    Mg(
      e,
      u,
      t,
      _n,
      n === null ? by : function() {
        return Ng(e), n(l);
      }
    );
  }
  function Ag(e) {
    var t = e.memoizedState;
    if (t !== null) return t;
    t = {
      memoizedState: _n,
      baseState: _n,
      baseQueue: null,
      queue: {
        pending: null,
        lanes: 0,
        dispatch: null,
        lastRenderedReducer: Mn,
        lastRenderedState: _n
      },
      next: null
    };
    var n = {};
    return t.next = {
      memoizedState: n,
      baseState: n,
      baseQueue: null,
      queue: {
        pending: null,
        lanes: 0,
        dispatch: null,
        lastRenderedReducer: Mn,
        lastRenderedState: n
      },
      next: null
    }, e.memoizedState = t, e = e.alternate, e !== null && (e.memoizedState = t), t;
  }
  function Ng(e) {
    var t = Ag(e);
    t.next === null && (t = e.alternate.memoizedState), Su(
      e,
      t.next.queue,
      {},
      wt()
    );
  }
  function ac() {
    return tt(Ua);
  }
  function jg() {
    return Ge().memoizedState;
  }
  function Ug() {
    return Ge().memoizedState;
  }
  function Cy(e) {
    for (var t = e.return; t !== null; ) {
      switch (t.tag) {
        case 24:
        case 3:
          var n = wt();
          e = kn(n);
          var l = Wn(t, e, n);
          l !== null && (yt(l, t, n), gu(l, t, n)), t = { cache: Ar() }, e.payload = t;
          return;
      }
      t = t.return;
    }
  }
  function Ey(e, t, n) {
    var l = wt();
    n = {
      lane: l,
      revertLane: 0,
      gesture: null,
      action: n,
      hasEagerState: !1,
      eagerState: null,
      next: null
    }, Gi(e) ? Vg(t, n) : (n = Er(e, t, n, l), n !== null && (yt(n, e, l), Lg(n, t, l)));
  }
  function Hg(e, t, n) {
    var l = wt();
    Su(e, t, n, l);
  }
  function Su(e, t, n, l) {
    var u = {
      lane: l,
      revertLane: 0,
      gesture: null,
      action: n,
      hasEagerState: !1,
      eagerState: null,
      next: null
    };
    if (Gi(e)) Vg(t, u);
    else {
      var i = e.alternate;
      if (e.lanes === 0 && (i === null || i.lanes === 0) && (i = t.lastRenderedReducer, i !== null))
        try {
          var f = t.lastRenderedState, g = i(f, n);
          if (u.hasEagerState = !0, u.eagerState = g, xt(g, f))
            return hi(e, t, u, 0), Ae === null && vi(), !1;
        } catch {
        } finally {
        }
      if (n = Er(e, t, u, l), n !== null)
        return yt(n, e, l), Lg(n, t, l), !0;
    }
    return !1;
  }
  function uc(e, t, n, l) {
    if (l = {
      lane: 2,
      revertLane: Ic(),
      gesture: null,
      action: l,
      hasEagerState: !1,
      eagerState: null,
      next: null
    }, Gi(e)) {
      if (t) throw Error(c(479));
    } else
      t = Er(
        e,
        n,
        l,
        2
      ), t !== null && yt(t, e, 2);
  }
  function Gi(e) {
    var t = e.alternate;
    return e === fe || t !== null && t === fe;
  }
  function Vg(e, t) {
    ma = Ni = !0;
    var n = e.pending;
    n === null ? t.next = t : (t.next = n.next, n.next = t), e.pending = t;
  }
  function Lg(e, t, n) {
    if ((n & 4194048) !== 0) {
      var l = t.lanes;
      l &= e.pendingLanes, n |= l, t.lanes = n, Bf(e, n);
    }
  }
  var qi = {
    readContext: tt,
    use: Hi,
    useCallback: Le,
    useContext: Le,
    useEffect: Le,
    useImperativeHandle: Le,
    useLayoutEffect: Le,
    useInsertionEffect: Le,
    useMemo: Le,
    useReducer: Le,
    useRef: Le,
    useState: Le,
    useDebugValue: Le,
    useDeferredValue: Le,
    useTransition: Le,
    useSyncExternalStore: Le,
    useId: Le,
    useHostTransitionStatus: Le,
    useFormState: Le,
    useActionState: Le,
    useOptimistic: Le,
    useMemoCache: Le,
    useCacheRefresh: Le,
    useEffectEvent: Le
  }, Bg = {
    readContext: tt,
    use: Hi,
    useCallback: function(e, t) {
      return st().memoizedState = [
        e,
        t === void 0 ? null : t
      ], e;
    },
    useContext: tt,
    useEffect: Cg,
    useImperativeHandle: function(e, t, n) {
      n = n != null ? n.concat([e]) : null, Li(
        4194308,
        4,
        Tg.bind(null, t, e),
        n
      );
    },
    useLayoutEffect: function(e, t) {
      return Li(4194308, 4, e, t);
    },
    useInsertionEffect: function(e, t) {
      Li(4, 2, e, t);
    },
    useMemo: function(e, t) {
      var n = st();
      t = t === void 0 ? null : t;
      var l = e();
      if (Vl) {
        Xn(!0);
        try {
          e();
        } finally {
          Xn(!1);
        }
      }
      return n.memoizedState = [l, t], l;
    },
    useReducer: function(e, t, n) {
      var l = st();
      if (n !== void 0) {
        var u = n(t);
        if (Vl) {
          Xn(!0);
          try {
            n(t);
          } finally {
            Xn(!1);
          }
        }
      } else u = t;
      return l.memoizedState = l.baseState = u, e = {
        pending: null,
        lanes: 0,
        dispatch: null,
        lastRenderedReducer: e,
        lastRenderedState: u
      }, l.queue = e, e = e.dispatch = Ey.bind(
        null,
        fe,
        e
      ), [l.memoizedState, e];
    },
    useRef: function(e) {
      var t = st();
      return e = { current: e }, t.memoizedState = e;
    },
    useState: function(e) {
      e = kr(e);
      var t = e.queue, n = Hg.bind(null, fe, t);
      return t.dispatch = n, [e.memoizedState, n];
    },
    useDebugValue: tc,
    useDeferredValue: function(e, t) {
      var n = st();
      return nc(n, e, t);
    },
    useTransition: function() {
      var e = kr(!1);
      return e = Mg.bind(
        null,
        fe,
        e.queue,
        !0,
        !1
      ), st().memoizedState = e, [!1, e];
    },
    useSyncExternalStore: function(e, t, n) {
      var l = fe, u = st();
      if (ge) {
        if (n === void 0)
          throw Error(c(407));
        n = n();
      } else {
        if (n = t(), Ae === null)
          throw Error(c(349));
        (ve & 127) !== 0 || ig(l, t, n);
      }
      u.memoizedState = n;
      var i = { value: n, getSnapshot: t };
      return u.queue = i, Cg(rg.bind(null, l, i, e), [
        e
      ]), l.flags |= 2048, va(
        9,
        { destroy: void 0 },
        og.bind(
          null,
          l,
          i,
          n,
          t
        ),
        null
      ), n;
    },
    useId: function() {
      var e = st(), t = Ae.identifierPrefix;
      if (ge) {
        var n = an, l = ln;
        n = (l & ~(1 << 32 - Ct(l) - 1)).toString(32) + n, t = "_" + t + "R_" + n, n = ji++, 0 < n && (t += "H" + n.toString(32)), t += "_";
      } else
        n = vy++, t = "_" + t + "r_" + n.toString(32) + "_";
      return e.memoizedState = t;
    },
    useHostTransitionStatus: ac,
    useFormState: hg,
    useActionState: hg,
    useOptimistic: function(e) {
      var t = st();
      t.memoizedState = t.baseState = e;
      var n = {
        pending: null,
        lanes: 0,
        dispatch: null,
        lastRenderedReducer: null,
        lastRenderedState: null
      };
      return t.queue = n, t = uc.bind(
        null,
        fe,
        !0,
        n
      ), n.dispatch = t, [e, t];
    },
    useMemoCache: Ir,
    useCacheRefresh: function() {
      return st().memoizedState = Cy.bind(
        null,
        fe
      );
    },
    useEffectEvent: function(e) {
      var t = st(), n = { impl: e };
      return t.memoizedState = n, function() {
        if ((xe & 2) !== 0)
          throw Error(c(440));
        return n.impl.apply(void 0, arguments);
      };
    }
  }, Gg = {
    readContext: tt,
    use: Hi,
    useCallback: Og,
    useContext: tt,
    useEffect: ec,
    useImperativeHandle: Dg,
    useInsertionEffect: xg,
    useLayoutEffect: Rg,
    useMemo: wg,
    useReducer: Vi,
    useRef: bg,
    useState: function() {
      return Vi(Mn);
    },
    useDebugValue: tc,
    useDeferredValue: function(e, t) {
      var n = Ge();
      return zg(
        n,
        ze.memoizedState,
        e,
        t
      );
    },
    useTransition: function() {
      var e = Vi(Mn)[0], t = Ge().memoizedState;
      return [
        typeof e == "boolean" ? e : yu(e),
        t
      ];
    },
    useSyncExternalStore: ug,
    useId: jg,
    useHostTransitionStatus: ac,
    useFormState: yg,
    useActionState: yg,
    useOptimistic: function(e, t) {
      var n = Ge();
      return fg(n, ze, e, t);
    },
    useMemoCache: Ir,
    useCacheRefresh: Ug,
    useEffectEvent: Eg
  }, xy = {
    readContext: tt,
    use: Hi,
    useCallback: Og,
    useContext: tt,
    useEffect: ec,
    useImperativeHandle: Dg,
    useInsertionEffect: xg,
    useLayoutEffect: Rg,
    useMemo: wg,
    useReducer: Pr,
    useRef: bg,
    useState: function() {
      return Pr(Mn);
    },
    useDebugValue: tc,
    useDeferredValue: function(e, t) {
      var n = Ge();
      return ze === null ? nc(n, e, t) : zg(
        n,
        ze.memoizedState,
        e,
        t
      );
    },
    useTransition: function() {
      var e = Pr(Mn)[0], t = Ge().memoizedState;
      return [
        typeof e == "boolean" ? e : yu(e),
        t
      ];
    },
    useSyncExternalStore: ug,
    useId: jg,
    useHostTransitionStatus: ac,
    useFormState: _g,
    useActionState: _g,
    useOptimistic: function(e, t) {
      var n = Ge();
      return ze !== null ? fg(n, ze, e, t) : (n.baseState = e, [e, n.queue.dispatch]);
    },
    useMemoCache: Ir,
    useCacheRefresh: Ug,
    useEffectEvent: Eg
  };
  function ic(e, t, n, l) {
    t = e.memoizedState, n = n(l, t), n = n == null ? t : q({}, t, n), e.memoizedState = n, e.lanes === 0 && (e.updateQueue.baseState = n);
  }
  var oc = {
    enqueueSetState: function(e, t, n) {
      e = e._reactInternals;
      var l = wt(), u = kn(l);
      u.payload = t, n != null && (u.callback = n), t = Wn(e, u, l), t !== null && (yt(t, e, l), gu(t, e, l));
    },
    enqueueReplaceState: function(e, t, n) {
      e = e._reactInternals;
      var l = wt(), u = kn(l);
      u.tag = 1, u.payload = t, n != null && (u.callback = n), t = Wn(e, u, l), t !== null && (yt(t, e, l), gu(t, e, l));
    },
    enqueueForceUpdate: function(e, t) {
      e = e._reactInternals;
      var n = wt(), l = kn(n);
      l.tag = 2, t != null && (l.callback = t), t = Wn(e, l, n), t !== null && (yt(t, e, n), gu(t, e, n));
    }
  };
  function qg(e, t, n, l, u, i, f) {
    return e = e.stateNode, typeof e.shouldComponentUpdate == "function" ? e.shouldComponentUpdate(l, i, f) : t.prototype && t.prototype.isPureReactComponent ? !uu(n, l) || !uu(u, i) : !0;
  }
  function Yg(e, t, n, l) {
    e = t.state, typeof t.componentWillReceiveProps == "function" && t.componentWillReceiveProps(n, l), typeof t.UNSAFE_componentWillReceiveProps == "function" && t.UNSAFE_componentWillReceiveProps(n, l), t.state !== e && oc.enqueueReplaceState(t, t.state, null);
  }
  function Ll(e, t) {
    var n = t;
    if ("ref" in t) {
      n = {};
      for (var l in t)
        l !== "ref" && (n[l] = t[l]);
    }
    if (e = e.defaultProps) {
      n === t && (n = q({}, n));
      for (var u in e)
        n[u] === void 0 && (n[u] = e[u]);
    }
    return n;
  }
  function Xg(e) {
    pi(e);
  }
  function Qg(e) {
    console.error(e);
  }
  function Fg(e) {
    pi(e);
  }
  function Yi(e, t) {
    try {
      var n = e.onUncaughtError;
      n(t.value, { componentStack: t.stack });
    } catch (l) {
      setTimeout(function() {
        throw l;
      });
    }
  }
  function Zg(e, t, n) {
    try {
      var l = e.onCaughtError;
      l(n.value, {
        componentStack: n.stack,
        errorBoundary: t.tag === 1 ? t.stateNode : null
      });
    } catch (u) {
      setTimeout(function() {
        throw u;
      });
    }
  }
  function rc(e, t, n) {
    return n = kn(n), n.tag = 3, n.payload = { element: null }, n.callback = function() {
      Yi(e, t);
    }, n;
  }
  function Kg(e) {
    return e = kn(e), e.tag = 3, e;
  }
  function $g(e, t, n, l) {
    var u = n.type.getDerivedStateFromError;
    if (typeof u == "function") {
      var i = l.value;
      e.payload = function() {
        return u(i);
      }, e.callback = function() {
        Zg(t, n, l);
      };
    }
    var f = n.stateNode;
    f !== null && typeof f.componentDidCatch == "function" && (e.callback = function() {
      Zg(t, n, l), typeof u != "function" && (ol === null ? ol = /* @__PURE__ */ new Set([this]) : ol.add(this));
      var g = l.stack;
      this.componentDidCatch(l.value, {
        componentStack: g !== null ? g : ""
      });
    });
  }
  function Ry(e, t, n, l, u) {
    if (n.flags |= 32768, l !== null && typeof l == "object" && typeof l.then == "function") {
      if (t = n.alternate, t !== null && zl(
        t,
        n,
        u,
        !0
      ), n = nt.current, n !== null) {
        switch (n.tag) {
          case 31:
          case 13:
          case 19:
            return ot === null ? co() : n.alternate === null && Be === 0 && (Be = 3), n.flags &= -257, n.flags |= 65536, n.lanes = u, l === Oi ? n.flags |= 16384 : (t = n.updateQueue, t === null ? n.updateQueue = /* @__PURE__ */ new Set([l]) : t.add(l), Zc(e, l, u)), !1;
          case 22:
            return n.flags |= 65536, l === Oi ? n.flags |= 16384 : (t = n.updateQueue, t === null ? (t = {
              transitions: null,
              markerInstances: null,
              retryQueue: /* @__PURE__ */ new Set([l])
            }, n.updateQueue = t) : (n = t.retryQueue, n === null ? t.retryQueue = /* @__PURE__ */ new Set([l]) : n.add(l)), Zc(e, l, u)), !1;
        }
        throw Error(c(435, n.tag));
      }
      return Zc(e, l, u), co(), !1;
    }
    if (ge)
      return t = nt.current, t !== null ? ((t.flags & 65536) === 0 && (t.flags |= 256), t.flags |= 65536, t.lanes = u, l !== Or && (e = Error(c(422), { cause: l }), ru(Ut(e, n)))) : (l !== Or && (t = Error(c(423), {
        cause: l
      }), ru(
        Ut(t, n)
      )), e = e.current.alternate, e.flags |= 65536, u &= -u, e.lanes |= u, l = Ut(l, n), u = rc(
        e.stateNode,
        l,
        u
      ), Lr(e, u), Be !== 4 && (Be = 2)), !1;
    var i = Error(c(520), { cause: l });
    if (i = Ut(i, n), Du === null ? Du = [i] : Du.push(i), Be !== 4 && (Be = 2), t === null) return !0;
    l = Ut(l, n), n = t;
    do {
      switch (n.tag) {
        case 3:
          return n.flags |= 65536, e = u & -u, n.lanes |= e, e = rc(n.stateNode, l, e), Lr(n, e), !1;
        case 1:
          if (t = n.type, i = n.stateNode, (n.flags & 128) === 0 && (typeof t.getDerivedStateFromError == "function" || i !== null && typeof i.componentDidCatch == "function" && (ol === null || !ol.has(i))))
            return n.flags |= 65536, u &= -u, n.lanes |= u, u = Kg(u), $g(
              u,
              e,
              n,
              l
            ), Lr(n, u), !1;
          break;
        case 22:
          if (n.memoizedState !== null)
            return n.flags |= 65536, !1;
      }
      n = n.return;
    } while (n !== null);
    return !1;
  }
  var cc = Error(c(461)), Qe = !1;
  function Ke(e, t, n, l) {
    t.child = e === null ? kd(t, null, n, l) : Hl(
      t,
      e.child,
      n,
      l
    );
  }
  function Ig(e, t, n, l, u) {
    n = n.render;
    var i = t.ref;
    if ("ref" in l) {
      var f = {};
      for (var g in l)
        g !== "ref" && (f[g] = l[g]);
    } else f = l;
    return Ml(t), l = Fr(
      e,
      t,
      n,
      f,
      i,
      u
    ), g = Zr(), e !== null && !Qe ? (Kr(e, t, u), An(e, t, u)) : (ge && g && bi(t), t.flags |= 1, Ke(e, t, l, u), t.child);
  }
  function Jg(e, t, n, l, u) {
    if (e === null) {
      var i = n.type;
      return typeof i == "function" && !xr(i) && i.defaultProps === void 0 && n.compare === null ? (t.tag = 15, t.type = i, Pg(
        e,
        t,
        i,
        l,
        u
      )) : (e = Si(
        n.type,
        null,
        l,
        t,
        t.mode,
        u
      ), e.ref = t.ref, e.return = t, t.child = e);
    }
    if (i = e.child, !hc(e, u)) {
      var f = i.memoizedProps;
      if (n = n.compare, n = n !== null ? n : uu, n(f, l) && e.ref === t.ref)
        return An(e, t, u);
    }
    return t.flags |= 1, e = Tn(i, l), e.ref = t.ref, e.return = t, t.child = e;
  }
  function Pg(e, t, n, l, u) {
    if (e !== null) {
      var i = e.memoizedProps;
      if (uu(i, l) && e.ref === t.ref)
        if (Qe = !1, t.pendingProps = l = i, hc(e, u))
          (e.flags & 131072) !== 0 && (Qe = !0);
        else
          return t.lanes = e.lanes, An(e, t, u);
    }
    return sc(
      e,
      t,
      n,
      l,
      u
    );
  }
  function kg(e, t, n, l) {
    var u = l.children, i = e !== null ? e.memoizedState : null;
    if (e === null && t.stateNode === null && (t.stateNode = {
      _visibility: 1,
      _pendingMarkers: null,
      _retryCache: null,
      _transitions: null
    }), l.mode === "hidden") {
      if ((t.flags & 128) !== 0) {
        if (i = i !== null ? i.baseLanes | n : n, e !== null) {
          for (l = t.child = e.child, u = 0; l !== null; )
            u = u | l.lanes | l.childLanes, l = l.sibling;
          l = u & ~i;
        } else l = 0, t.child = null;
        return Wg(
          e,
          t,
          i,
          n,
          l
        );
      }
      if ((n & 536870912) !== 0)
        t.memoizedState = { baseLanes: 0, cachePool: null }, e !== null && Ti(
          t,
          i !== null ? i.cachePool : null
        ), i !== null ? tg(t, i) : Gr(), ng(t);
      else
        return l = t.lanes = 536870912, Wg(
          e,
          t,
          i !== null ? i.baseLanes | n : n,
          n,
          l
        );
    } else
      i !== null ? (Ti(t, i.cachePool), tg(t, i), nl(), t.memoizedState = null) : (e !== null && Ti(t, null), Gr(), nl());
    return Ke(e, t, u, n), t.child;
  }
  function _u(e, t) {
    return e !== null && e.tag === 22 || t.stateNode !== null || (t.stateNode = {
      _visibility: 1,
      _pendingMarkers: null,
      _retryCache: null,
      _transitions: null
    }), t.sibling;
  }
  function Wg(e, t, n, l, u) {
    var i = jr();
    return i = i === null ? null : { parent: Ye._currentValue, pool: i }, t.memoizedState = {
      baseLanes: n,
      cachePool: i
    }, e !== null && Ti(t, null), Gr(), ng(t), e !== null && zl(e, t, l, !0), t.childLanes = u, null;
  }
  function Xi(e, t) {
    return t = Qi(
      { mode: t.mode, children: t.children },
      e.mode
    ), t.ref = e.ref, e.child = t, t.return = e, t;
  }
  function em(e, t, n) {
    return Hl(t, e.child, null, n), e = Xi(t, t.pendingProps), e.flags |= 2, Rt(t), t.memoizedState = null, e;
  }
  function Ty(e, t, n) {
    var l = t.pendingProps, u = (t.flags & 128) !== 0;
    if (t.flags &= -129, e === null) {
      if (ge) {
        if (l.mode === "hidden")
          return e = Xi(t, l), t.lanes = 536870912, e.memoizedState = { baseLanes: 0, cachePool: null }, _u(null, e);
        if (Yr(t), (e = je) ? (e = Tp(
          e,
          Lt
        ), e = e !== null && e.data === "&" ? e : null, e !== null && (t.memoizedState = {
          dehydrated: e,
          treeContext: Zn !== null ? { id: ln, overflow: an } : null,
          retryLane: 536870912,
          hydrationErrors: null
        }, n = Vd(e), n.return = t, t.child = n, Je = t, je = null)) : e = null, e === null) throw $n(t);
        return t.lanes = 536870912, null;
      }
      return Xi(t, l);
    }
    var i = e.memoizedState;
    if (i !== null) {
      var f = i.dehydrated;
      if (Yr(t), u)
        if (t.flags & 256)
          t.flags &= -257, t = em(
            e,
            t,
            n
          );
        else if (t.memoizedState !== null)
          t.child = e.child, t.flags |= 128, t = null;
        else throw Error(c(558));
      else if (Qe || zl(e, t, n, !1), u = (n & e.childLanes) !== 0, Qe || u) {
        if (el.current === null) {
          if (l = Ae, l !== null && (f = Gf(l, n), f !== 0 && f !== i.retryLane))
            throw i.retryLane = f, Tl(e, f), yt(l, e, f), cc;
          co();
        }
        t = em(
          e,
          t,
          n
        );
      } else
        e = i.treeContext, je = Gt(f.nextSibling), Je = t, ge = !0, Kn = null, Lt = !1, e !== null && Gd(t, e), t = Xi(t, l), t.flags |= 134221824;
      return t;
    }
    return e = Tn(e.child, {
      mode: l.mode,
      children: l.children
    }), e.ref = t.ref, t.child = e, e.return = t, e;
  }
  function ha(e, t) {
    var n = t.ref;
    if (n === null)
      e !== null && e.ref !== null && (t.flags |= 4194816);
    else {
      if (typeof n != "function" && typeof n != "object")
        throw Error(c(284));
      (e === null || e.ref !== n) && (t.flags |= 4194816);
    }
  }
  function sc(e, t, n, l, u) {
    return Ml(t), n = Fr(
      e,
      t,
      n,
      l,
      void 0,
      u
    ), l = Zr(), e !== null && !Qe ? (Kr(e, t, u), An(e, t, u)) : (ge && l && bi(t), t.flags |= 1, Ke(e, t, n, u), t.child);
  }
  function tm(e, t, n, l, u, i) {
    return Ml(t), t.updateQueue = null, n = ag(
      t,
      l,
      n,
      u
    ), lg(e), l = Zr(), e !== null && !Qe ? (Kr(e, t, i), An(e, t, i)) : (ge && l && bi(t), t.flags |= 1, Ke(e, t, n, i), t.child);
  }
  function nm(e, t, n, l, u) {
    if (Ml(t), t.stateNode === null) {
      var i = oa, f = n.contextType;
      typeof f == "object" && f !== null && (i = tt(f)), i = new n(l, i), t.memoizedState = i.state !== null && i.state !== void 0 ? i.state : null, i.updater = oc, t.stateNode = i, i._reactInternals = t, i = t.stateNode, i.props = l, i.state = t.memoizedState, i.refs = {}, Hr(t), f = n.contextType, i.context = typeof f == "object" && f !== null ? tt(f) : oa, i.state = t.memoizedState, f = n.getDerivedStateFromProps, typeof f == "function" && (ic(
        t,
        n,
        f,
        l
      ), i.state = t.memoizedState), typeof n.getDerivedStateFromProps == "function" || typeof i.getSnapshotBeforeUpdate == "function" || typeof i.UNSAFE_componentWillMount != "function" && typeof i.componentWillMount != "function" || (f = i.state, typeof i.componentWillMount == "function" && i.componentWillMount(), typeof i.UNSAFE_componentWillMount == "function" && i.UNSAFE_componentWillMount(), f !== i.state && oc.enqueueReplaceState(i, i.state, null), pu(t, l, i, u), mu(), i.state = t.memoizedState), typeof i.componentDidMount == "function" && (t.flags |= 4194308), l = !0;
    } else if (e === null) {
      i = t.stateNode;
      var g = t.memoizedProps, y = Ll(n, g);
      i.props = y;
      var D = i.context, A = n.contextType;
      f = oa, typeof A == "object" && A !== null && (f = tt(A));
      var H = n.getDerivedStateFromProps;
      A = typeof H == "function" || typeof i.getSnapshotBeforeUpdate == "function", g = t.pendingProps !== g, A || typeof i.UNSAFE_componentWillReceiveProps != "function" && typeof i.componentWillReceiveProps != "function" || (g || D !== f) && Yg(
        t,
        i,
        l,
        f
      ), Pn = !1;
      var R = t.memoizedState;
      i.state = R, pu(t, l, i, u), mu(), D = t.memoizedState, g || R !== D || Pn ? (typeof H == "function" && (ic(
        t,
        n,
        H,
        l
      ), D = t.memoizedState), (y = Pn || qg(
        t,
        n,
        y,
        l,
        R,
        D,
        f
      )) ? (A || typeof i.UNSAFE_componentWillMount != "function" && typeof i.componentWillMount != "function" || (typeof i.componentWillMount == "function" && i.componentWillMount(), typeof i.UNSAFE_componentWillMount == "function" && i.UNSAFE_componentWillMount()), typeof i.componentDidMount == "function" && (t.flags |= 4194308)) : (typeof i.componentDidMount == "function" && (t.flags |= 4194308), t.memoizedProps = l, t.memoizedState = D), i.props = l, i.state = D, i.context = f, l = y) : (typeof i.componentDidMount == "function" && (t.flags |= 4194308), l = !1);
    } else {
      i = t.stateNode, Vr(e, t), f = t.memoizedProps, A = Ll(n, f), i.props = A, H = t.pendingProps, R = i.context, D = n.contextType, y = oa, typeof D == "object" && D !== null && (y = tt(D)), g = n.getDerivedStateFromProps, (D = typeof g == "function" || typeof i.getSnapshotBeforeUpdate == "function") || typeof i.UNSAFE_componentWillReceiveProps != "function" && typeof i.componentWillReceiveProps != "function" || (f !== H || R !== y) && Yg(
        t,
        i,
        l,
        y
      ), Pn = !1, R = t.memoizedState, i.state = R, pu(t, l, i, u), mu();
      var M = t.memoizedState;
      f !== H || R !== M || Pn || e !== null && e.dependencies !== null && xi(e.dependencies) ? (typeof g == "function" && (ic(
        t,
        n,
        g,
        l
      ), M = t.memoizedState), (A = Pn || qg(
        t,
        n,
        A,
        l,
        R,
        M,
        y
      ) || e !== null && e.dependencies !== null && xi(e.dependencies)) ? (D || typeof i.UNSAFE_componentWillUpdate != "function" && typeof i.componentWillUpdate != "function" || (typeof i.componentWillUpdate == "function" && i.componentWillUpdate(l, M, y), typeof i.UNSAFE_componentWillUpdate == "function" && i.UNSAFE_componentWillUpdate(
        l,
        M,
        y
      )), typeof i.componentDidUpdate == "function" && (t.flags |= 4), typeof i.getSnapshotBeforeUpdate == "function" && (t.flags |= 1024)) : (typeof i.componentDidUpdate != "function" || f === e.memoizedProps && R === e.memoizedState || (t.flags |= 4), typeof i.getSnapshotBeforeUpdate != "function" || f === e.memoizedProps && R === e.memoizedState || (t.flags |= 1024), t.memoizedProps = l, t.memoizedState = M), i.props = l, i.state = M, i.context = y, l = A) : (typeof i.componentDidUpdate != "function" || f === e.memoizedProps && R === e.memoizedState || (t.flags |= 4), typeof i.getSnapshotBeforeUpdate != "function" || f === e.memoizedProps && R === e.memoizedState || (t.flags |= 1024), l = !1);
    }
    return i = l, ha(e, t), l = (t.flags & 128) !== 0, i || l ? (i = t.stateNode, n = l && typeof n.getDerivedStateFromError != "function" ? null : i.render(), t.flags |= 1, e !== null && l ? (t.child = Hl(
      t,
      e.child,
      null,
      u
    ), t.child = Hl(
      t,
      null,
      n,
      u
    )) : Ke(e, t, n, u), t.memoizedState = i.state, e = t.child) : e = An(
      e,
      t,
      u
    ), e;
  }
  function lm(e, t, n, l) {
    return Ol(), t.flags |= 256, Ke(e, t, n, l), t.child;
  }
  var fc = {
    dehydrated: null,
    treeContext: null,
    retryLane: 0,
    hydrationErrors: null
  };
  function dc(e) {
    return { baseLanes: e, cachePool: Zd() };
  }
  function gc(e, t, n) {
    return e = e !== null ? e.childLanes & ~n : 0, t && (e |= Ot), e;
  }
  function am(e, t, n) {
    var l = t.pendingProps, u = !1, i = (t.flags & 128) !== 0, f;
    if ((f = i) || (f = e !== null && e.memoizedState === null ? !1 : (lt.current & 2) !== 0), f && (u = !0, t.flags &= -129), f = (t.flags & 32) !== 0, t.flags &= -33, e === null) {
      if (ge) {
        if (u ? tl(t) : nl(), (e = je) ? (e = Tp(
          e,
          Lt
        ), e = e !== null && e.data !== "&" ? e : null, e !== null && (t.memoizedState = {
          dehydrated: e,
          treeContext: Zn !== null ? { id: ln, overflow: an } : null,
          retryLane: 536870912,
          hydrationErrors: null
        }, n = Vd(e), n.return = t, t.child = n, Je = t, je = null)) : e = null, e === null) throw $n(t);
        return ds(e) ? t.lanes = 32 : t.lanes = 536870912, null;
      }
      return i = l.children, l = l.fallback, u ? (nl(), u = t.mode, i = Qi(
        { mode: "hidden", children: i },
        u
      ), l = Dl(
        l,
        u,
        n,
        null
      ), i.return = t, l.return = t, i.sibling = l, t.child = i, l = t.child, l.memoizedState = dc(n), l.childLanes = gc(
        e,
        f,
        n
      ), t.memoizedState = fc, _u(null, l)) : (tl(t), mc(t, i));
    }
    var g = e.memoizedState;
    if (g !== null) {
      var y = g.dehydrated;
      if (y !== null)
        return Dy(
          e,
          t,
          i,
          f,
          l,
          y,
          g,
          n
        );
    }
    return u ? (nl(), u = l.fallback, i = t.mode, g = e.child, y = g.sibling, l = Tn(g, {
      mode: "hidden",
      children: l.children
    }), l.subtreeFlags = g.subtreeFlags & 1206910976, y !== null ? u = Tn(y, u) : (u = Dl(
      u,
      i,
      n,
      null
    ), u.flags |= 2), u.return = t, l.return = t, l.sibling = u, t.child = l, _u(null, l), l = t.child, u = e.child.memoizedState, u === null ? u = dc(n) : (i = u.cachePool, i !== null ? (g = Ye._currentValue, i = i.parent !== g ? { parent: g, pool: g } : i) : i = Zd(), u = {
      baseLanes: u.baseLanes | n,
      cachePool: i
    }), l.memoizedState = u, l.childLanes = gc(
      e,
      f,
      n
    ), t.memoizedState = fc, _u(e.child, l)) : (tl(t), n = e.child, e = n.sibling, n = Tn(n, {
      mode: "visible",
      children: l.children
    }), n.return = t, n.sibling = null, e !== null && (f = t.deletions, f === null ? (t.deletions = [e], t.flags |= 16) : f.push(e)), t.child = n, t.memoizedState = null, n);
  }
  function mc(e, t) {
    return t = Qi(
      { mode: "visible", children: t },
      e.mode
    ), t.return = e, e.child = t;
  }
  function Qi(e, t) {
    return e = mt(22, e, null, t), e.lanes = 0, e;
  }
  function Fi(e, t, n) {
    return Hl(t, e.child, null, n), e = mc(
      t,
      t.pendingProps.children
    ), e.flags |= 2, t.memoizedState = null, e;
  }
  function Dy(e, t, n, l, u, i, f, g) {
    if (n)
      return t.flags & 256 ? (tl(t), t.flags &= -257, Fi(
        e,
        t,
        g
      )) : t.memoizedState !== null ? (nl(), t.child = e.child, t.flags |= 128, null) : (nl(), i = u.fallback, f = t.mode, u = Qi(
        { mode: "visible", children: u.children },
        f
      ), i = Dl(
        i,
        f,
        g,
        null
      ), i.flags |= 2, u.return = t, i.return = t, u.sibling = i, t.child = u, Hl(t, e.child, null, g), u = t.child, u.memoizedState = dc(g), u.childLanes = gc(
        e,
        l,
        g
      ), t.memoizedState = fc, _u(null, u));
    if (tl(t), ds(i)) {
      if (l = i.nextSibling && i.nextSibling.dataset, l) var y = l.dgst;
      return l = y, l !== "" && (u = Error(c(419)), u.stack = "", u.digest = l, ru({ value: u, source: null, stack: null })), Fi(
        e,
        t,
        g
      );
    }
    if (Qe || zl(e, t, g, !1), l = (g & e.childLanes) !== 0, Qe || l) {
      if (el.current !== null)
        return Fi(
          e,
          t,
          g
        );
      if (l = Ae, l !== null && (u = Gf(
        l,
        g
      ), u !== 0 && u !== f.retryLane))
        throw f.retryLane = u, Tl(e, u), yt(l, e, u), cc;
      return fs(i) || co(), Fi(
        e,
        t,
        g
      );
    }
    return fs(i) ? (t.flags |= 192, t.child = e.child, null) : (e = f.treeContext, je = Gt(i.nextSibling), Je = t, ge = !0, Kn = null, Lt = !1, e !== null && Gd(t, e), t = mc(
      t,
      u.children
    ), t.flags |= 134221824, t);
  }
  function um(e, t, n) {
    e.lanes |= t;
    var l = e.alternate;
    l !== null && (l.lanes |= t), Ei(e.return, t, n);
  }
  function im(e) {
    for (var t = null; e !== null; ) {
      var n = e.alternate;
      n !== null && Ai(n) === null && (t = e), e = e.sibling;
    }
    return t;
  }
  function Zi(e, t, n, l, u, i) {
    var f = e.memoizedState;
    f === null ? e.memoizedState = {
      isBackwards: t,
      rendering: null,
      renderingStartTime: 0,
      last: l,
      tail: n,
      tailMode: u,
      treeForkCount: i
    } : (f.isBackwards = t, f.rendering = null, f.renderingStartTime = 0, f.last = l, f.tail = n, f.tailMode = u, f.treeForkCount = i);
  }
  function pc(e) {
    var t = e.child;
    for (e.child = null; t !== null; ) {
      var n = t.sibling;
      t.sibling = e.child, e.child = t, t = n;
    }
  }
  function vc(e, t, n) {
    var l = t.pendingProps, u = l.revealOrder, i = l.tail;
    l = l.children;
    var f = lt.current;
    if (t.flags & 128)
      return vu(t, f), null;
    var g = (f & 2) !== 0;
    if (g ? (f = f & 1 | 2, t.flags |= 128) : f &= 1, vu(t, f), u === "backwards" && e !== null ? (pc(e), Ke(e, t, l, n), pc(e)) : Ke(e, t, l, n), l = ge ? ou : 0, !g && e !== null && (e.flags & 128) !== 0)
      e: for (e = t.child; e !== null; ) {
        if (e.tag === 13)
          e.memoizedState !== null && um(e, n, t);
        else if (e.tag === 19)
          um(e, n, t);
        else if (e.child !== null) {
          e.child.return = e, e = e.child;
          continue;
        }
        if (e === t) break e;
        for (; e.sibling === null; ) {
          if (e.return === null || e.return === t)
            break e;
          e = e.return;
        }
        e.sibling.return = e.return, e = e.sibling;
      }
    switch (u) {
      case "backwards":
        n = im(t.child), n === null ? (u = t.child, t.child = null) : (u = n.sibling, n.sibling = null, pc(t)), Zi(
          t,
          !0,
          u,
          null,
          i,
          l
        );
        break;
      case "unstable_legacy-backwards":
        for (n = null, u = t.child, t.child = null; u !== null; ) {
          if (e = u.alternate, e !== null && Ai(e) === null) {
            t.child = u;
            break;
          }
          e = u.sibling, u.sibling = n, n = u, u = e;
        }
        Zi(
          t,
          !0,
          n,
          null,
          i,
          l
        );
        break;
      case "together":
        Zi(
          t,
          !1,
          null,
          null,
          void 0,
          l
        );
        break;
      case "independent":
        t.memoizedState = null;
        break;
      default:
        n = im(t.child), n === null ? (u = t.child, t.child = null) : (u = n.sibling, n.sibling = null), Zi(
          t,
          !1,
          u,
          n,
          i,
          l
        );
    }
    return t.child;
  }
  function om(e, t, n) {
    var l = t.pendingProps;
    return In(t, t.type, l.value), Ke(e, t, l.children, n), t.child;
  }
  function An(e, t, n) {
    if (e !== null && (t.dependencies = e.dependencies), il |= t.lanes, (n & t.childLanes) === 0)
      if (e !== null) {
        if (zl(
          e,
          t,
          n,
          !1
        ), (n & t.childLanes) === 0)
          return null;
      } else return null;
    if (e !== null && t.child !== e.child)
      throw Error(c(153));
    if (t.child !== null) {
      for (e = t.child, n = Tn(e, e.pendingProps), t.child = n, n.return = t; e.sibling !== null; )
        e = e.sibling, n = n.sibling = Tn(e, e.pendingProps), n.return = t;
      n.sibling = null;
    }
    return t.child;
  }
  function hc(e, t) {
    return (e.lanes & t) !== 0 ? !0 : (e = e.dependencies, !!(e !== null && xi(e)));
  }
  function Oy(e, t, n) {
    switch (t.tag) {
      case 3:
        Pu(t, t.stateNode.containerInfo), In(t, Ye, e.memoizedState.cache), Ol();
        break;
      case 27:
      case 5:
        Qo(t);
        break;
      case 4:
        Pu(t, t.stateNode.containerInfo);
        break;
      case 10:
        In(
          t,
          t.type,
          t.memoizedProps.value
        );
        break;
      case 31:
        if (t.memoizedState !== null)
          return t.flags |= 128, Yr(t), null;
        break;
      case 13:
        var l = t.memoizedState;
        if (l !== null) {
          if (l.dehydrated !== null)
            return tl(t), t.flags |= 128, null;
          l = zl(
            e,
            t,
            n,
            !1
          );
          var u = t.child.childLanes;
          return l || (n & u) !== 0 ? am(e, t, n) : (tl(t), e = An(
            e,
            t,
            n
          ), e !== null ? e.sibling : null);
        }
        tl(t);
        break;
      case 19:
        if (t.flags & 128)
          return vc(
            e,
            t,
            n
          );
        if (u = (e.flags & 128) !== 0, l = (n & t.childLanes) !== 0, l || (zl(
          e,
          t,
          n,
          !1
        ), l = (n & t.childLanes) !== 0), u) {
          if (l)
            return vc(
              e,
              t,
              n
            );
          t.flags |= 128;
        }
        if (u = t.memoizedState, u !== null && (u.rendering = null, u.tail = null, u.lastEffect = null), vu(t, lt.current), l) break;
        return null;
      case 22:
        return t.lanes = 0, kg(
          e,
          t,
          n,
          t.pendingProps
        );
      case 24:
        In(t, Ye, e.memoizedState.cache);
    }
    return An(e, t, n);
  }
  function rm(e, t, n) {
    if (e !== null)
      if (e.memoizedProps !== t.pendingProps)
        Qe = !0;
      else {
        if (!hc(e, n) && (t.flags & 128) === 0)
          return Qe = !1, Oy(
            e,
            t,
            n
          );
        Qe = (e.flags & 131072) !== 0;
      }
    else
      Qe = !1, ge && (t.flags & 1048576) !== 0 && Bd(t, ou, t.index);
    switch (t.lanes = 0, t.tag) {
      case 16:
        e: {
          var l = t.pendingProps;
          if (e = jl(t.elementType), t.type = e, typeof e == "function")
            xr(e) ? (l = Ll(e, l), t.tag = 1, t = nm(
              null,
              t,
              e,
              l,
              n
            )) : (t.tag = 0, t = sc(
              null,
              t,
              e,
              l,
              n
            ));
          else {
            if (e != null) {
              var u = e.$$typeof;
              if (u === Z) {
                t.tag = 11, t = Ig(
                  null,
                  t,
                  e,
                  l,
                  n
                );
                break e;
              } else if (u === Me) {
                t.tag = 14, t = Jg(
                  null,
                  t,
                  e,
                  l,
                  n
                );
                break e;
              } else if (u === qe) {
                t.tag = 10, t.type = e, t = om(
                  null,
                  t,
                  n
                );
                break e;
              }
            }
            throw t = be(e) || e, Error(c(306, t, ""));
          }
        }
        return t;
      case 0:
        return sc(
          e,
          t,
          t.type,
          t.pendingProps,
          n
        );
      case 1:
        return l = t.type, u = Ll(
          l,
          t.pendingProps
        ), nm(
          e,
          t,
          l,
          u,
          n
        );
      case 3:
        e: {
          if (Pu(
            t,
            t.stateNode.containerInfo
          ), e === null) throw Error(c(387));
          l = t.pendingProps;
          var i = t.memoizedState;
          u = i.element, Vr(e, t), pu(t, l, null, n);
          var f = t.memoizedState;
          if (l = f.cache, In(t, Ye, l), l !== i.cache && Mr(
            t,
            [Ye],
            n,
            !0
          ), mu(), l = f.element, i.isDehydrated)
            if (i = {
              element: l,
              isDehydrated: !1,
              cache: f.cache
            }, t.updateQueue.baseState = i, t.memoizedState = i, t.flags & 256) {
              t = lm(
                e,
                t,
                l,
                n
              );
              break e;
            } else if (l !== u) {
              u = Ut(
                Error(c(424)),
                t
              ), ru(u), t = lm(
                e,
                t,
                l,
                n
              );
              break e;
            } else {
              switch (e = t.stateNode.containerInfo, e.nodeType) {
                case 9:
                  e = e.body;
                  break;
                default:
                  e = e.nodeName === "HTML" ? e.ownerDocument.body : e;
              }
              for (je = Gt(e.firstChild), Je = t, ge = !0, Kn = null, Lt = !0, n = kd(
                t,
                null,
                l,
                n
              ), t.child = n; n; )
                n.flags = n.flags & -3 | 134221824, n = n.sibling;
            }
          else {
            if (Ol(), l === u) {
              t = An(
                e,
                t,
                n
              );
              break e;
            }
            Ke(e, t, l, n);
          }
          t = t.child;
        }
        return t;
      case 26:
        return ha(e, t), e === null ? (n = Np(
          t.type,
          null,
          t.pendingProps,
          null
        )) ? t.memoizedState = n : ge || (t.stateNode = dp(
          t.type,
          t.pendingProps,
          qn.current,
          t
        )) : t.memoizedState = Np(
          t.type,
          e.memoizedProps,
          t.pendingProps,
          e.memoizedState
        ), null;
      case 27:
        return Qo(t), e === null && ge && (l = t.stateNode = wp(
          t.type,
          t.pendingProps,
          qn.current
        ), Je = t, Lt = !0, u = je, sl(t.type) ? (gs = u, je = Gt(l.firstChild)) : je = u), Ke(
          e,
          t,
          t.pendingProps.children,
          n
        ), ha(e, t), e === null && (t.flags |= 4194304), t.child;
      case 5:
        return e === null && ge && ((u = l = je) && (l = CS(
          l,
          t.type,
          t.pendingProps,
          Lt
        ), l !== null ? (t.stateNode = l, Je = t, je = Gt(l.firstChild), Lt = !1, u = !0) : u = !1), u || $n(t)), Qo(t), u = t.type, i = t.pendingProps, f = e !== null ? e.memoizedProps : null, l = i.children, as(u, i) ? l = null : f !== null && as(u, f) && (t.flags |= 32), t.memoizedState !== null && (u = Fr(
          e,
          t,
          hy,
          null,
          null,
          n
        ), Ua._currentValue = u), ha(e, t), Ke(e, t, l, n), t.child;
      case 6:
        return e === null && ge && ((e = n = je) && (n = ES(
          n,
          t.pendingProps,
          Lt
        ), n !== null ? (t.stateNode = n, Je = t, je = null, e = !0) : e = !1), e || $n(t)), null;
      case 13:
        return am(e, t, n);
      case 4:
        return Pu(
          t,
          t.stateNode.containerInfo
        ), l = t.pendingProps, e === null ? t.child = Hl(
          t,
          null,
          l,
          n
        ) : Ke(e, t, l, n), t.child;
      case 11:
        return Ig(
          e,
          t,
          t.type,
          t.pendingProps,
          n
        );
      case 7:
        return l = t.pendingProps, ha(e, t), Ke(e, t, l, n), t.child;
      case 8:
        return Ke(
          e,
          t,
          t.pendingProps.children,
          n
        ), t.child;
      case 12:
        return Ke(
          e,
          t,
          t.pendingProps.children,
          n
        ), t.child;
      case 10:
        return om(e, t, n);
      case 9:
        return u = t.type._context, l = t.pendingProps.children, Ml(t), u = tt(u), l = l(u), t.flags |= 1, Ke(e, t, l, n), t.child;
      case 14:
        return Jg(
          e,
          t,
          t.type,
          t.pendingProps,
          n
        );
      case 15:
        return Pg(
          e,
          t,
          t.type,
          t.pendingProps,
          n
        );
      case 19:
        return vc(e, t, n);
      case 31:
        return Ty(e, t, n);
      case 22:
        return kg(
          e,
          t,
          n,
          t.pendingProps
        );
      case 24:
        return Ml(t), l = tt(Ye), e === null ? (u = jr(), u === null && (u = Ae, i = Ar(), u.pooledCache = i, i.refCount++, i !== null && (u.pooledCacheLanes |= n), u = i), t.memoizedState = { parent: l, cache: u }, Hr(t), In(t, Ye, u)) : ((e.lanes & n) !== 0 && (Vr(e, t), pu(t, null, null, n), mu()), u = e.memoizedState, i = t.memoizedState, u.parent !== l ? (u = { parent: l, cache: l }, t.memoizedState = u, t.lanes === 0 && (t.memoizedState = t.updateQueue.baseState = u), In(t, Ye, l)) : (l = i.cache, In(t, Ye, l), l !== u.cache && Mr(
          t,
          [Ye],
          n,
          !0
        ))), Ke(
          e,
          t,
          t.pendingProps.children,
          n
        ), t.child;
      case 30:
        return t.stateNode === null && (t.stateNode = {
          autoName: null,
          paired: null,
          clones: null,
          ref: null
        }), l = t.pendingProps, l.name != null && l.name !== "auto" ? t.flags |= e === null ? 18882560 : 18874368 : ge && bi(t), e !== null && e.memoizedProps.name !== l.name ? t.flags |= 4194816 : ha(e, t), Ke(e, t, l.children, n), t.child;
      case 29:
        throw t.pendingProps;
    }
    throw Error(c(156, t.tag));
  }
  function Nn(e) {
    e.flags |= 4;
  }
  function yc(e, t, n, l, u) {
    var i;
    if ((i = (e.mode & 32) !== 0) && (i = n === null ? Vp(t, l) : Vp(t, l) && (l.src !== n.src || l.srcSet !== n.srcSet)), i) {
      if (e.flags |= 16777216, (u & 335544128) === u)
        if (e.stateNode.complete) e.flags |= 8192;
        else if (Xm()) e.flags |= 8192;
        else
          throw Ul = Oi, Ur;
    } else e.flags &= -16777217;
  }
  function cm(e, t) {
    if (t.type !== "stylesheet" || (t.state.loading & 4) !== 0)
      e.flags &= -16777217;
    else if (e.flags |= 16777216, !Lp(t))
      if (Xm()) e.flags |= 8192;
      else
        throw Ul = Oi, Ur;
  }
  function Ki(e, t) {
    t !== null && (e.flags |= 4), e.flags & 16384 && (t = e.tag !== 22 ? Vf() : 536870912, e.lanes |= t, Ca |= t);
  }
  function bu(e, t) {
    if (!ge)
      switch (e.tailMode) {
        case "visible":
          break;
        case "collapsed":
          for (var n = e.tail, l = null; n !== null; )
            n.alternate !== null && (l = n), n = n.sibling;
          l === null ? t || e.tail === null ? e.tail = null : e.tail.sibling = null : l.sibling = null;
          break;
        default:
          for (t = e.tail, n = null; t !== null; )
            t.alternate !== null && (n = t), t = t.sibling;
          n === null ? e.tail = null : n.sibling = null;
      }
  }
  function Ue(e) {
    var t = e.alternate !== null && e.alternate.child === e.child, n = 0, l = 0;
    if (t)
      for (var u = e.child; u !== null; )
        n |= u.lanes | u.childLanes, l |= u.subtreeFlags & 1206910976, l |= u.flags & 1206910976, u.return = e, u = u.sibling;
    else
      for (u = e.child; u !== null; )
        n |= u.lanes | u.childLanes, l |= u.subtreeFlags, l |= u.flags, u.return = e, u = u.sibling;
    return e.subtreeFlags |= l, e.childLanes = n, t;
  }
  function wy(e, t, n) {
    var l = t.pendingProps;
    switch (Dr(t), t.tag) {
      case 16:
      case 15:
      case 0:
      case 11:
      case 7:
      case 8:
      case 12:
      case 9:
      case 14:
        return Ue(t), null;
      case 1:
        return Ue(t), null;
      case 3:
        return n = t.stateNode, l = null, e !== null && (l = e.memoizedState.cache), t.memoizedState.cache !== l && (t.flags |= 2048), wn(Ye), $l(), n.pendingContext && (n.context = n.pendingContext, n.pendingContext = null), (e === null || e.child === null) && (sa(t) ? Nn(t) : e === null || e.memoizedState.isDehydrated && (t.flags & 256) === 0 || (t.flags |= 1024, wr())), Ue(t), null;
      case 26:
        var u = t.type, i = t.memoizedState;
        return e === null ? (Nn(t), i !== null ? (Ue(t), cm(t, i)) : (Ue(t), yc(
          t,
          u,
          null,
          l,
          n
        ))) : i ? i !== e.memoizedState ? (Nn(t), Ue(t), cm(t, i)) : (Ue(t), t.flags &= -16777217) : (e = e.memoizedProps, e !== l && Nn(t), Ue(t), yc(
          t,
          u,
          e,
          l,
          n
        )), null;
      case 27:
        if (ku(t), n = qn.current, u = t.type, e !== null && t.stateNode != null)
          e.memoizedProps !== l && Nn(t);
        else {
          if (!l) {
            if (t.stateNode === null)
              throw Error(c(166));
            return Ue(t), t.subtreeFlags &= -33554433, null;
          }
          e = tn.current, sa(t) ? qd(t) : (e = wp(u, l, n), t.stateNode = e, Nn(t));
        }
        return Ue(t), t.subtreeFlags &= -33554433, null;
      case 5:
        if (ku(t), u = t.type, e !== null && t.stateNode != null)
          e.memoizedProps !== l && Nn(t);
        else {
          if (!l) {
            if (t.stateNode === null)
              throw Error(c(166));
            return Ue(t), t.subtreeFlags &= -33554433, null;
          }
          if (i = tn.current, sa(t))
            qd(t);
          else {
            var f = Au(
              qn.current
            );
            switch (i) {
              case 1:
                i = f.createElementNS(
                  "http://www.w3.org/2000/svg",
                  u
                );
                break;
              case 2:
                i = f.createElementNS(
                  "http://www.w3.org/1998/Math/MathML",
                  u
                );
                break;
              default:
                switch (u) {
                  case "svg":
                    i = f.createElementNS(
                      "http://www.w3.org/2000/svg",
                      u
                    );
                    break;
                  case "math":
                    i = f.createElementNS(
                      "http://www.w3.org/1998/Math/MathML",
                      u
                    );
                    break;
                  case "script":
                    i = f.createElement("div"), i.innerHTML = "<script><\/script>", i = i.removeChild(
                      i.firstChild
                    );
                    break;
                  case "select":
                    i = typeof l.is == "string" ? f.createElement("select", {
                      is: l.is
                    }) : f.createElement("select"), l.multiple ? i.multiple = !0 : l.size && (i.size = l.size);
                    break;
                  default:
                    i = typeof l.is == "string" ? f.createElement(u, { is: l.is }) : f.createElement(u);
                }
            }
            i[et] = t, i[gt] = l;
            e: for (f = t.child; f !== null; ) {
              if (f.tag === 5 || f.tag === 6)
                i.appendChild(f.stateNode);
              else if (f.tag !== 4 && f.tag !== 27 && f.child !== null) {
                f.child.return = f, f = f.child;
                continue;
              }
              if (f === t) break e;
              for (; f.sibling === null; ) {
                if (f.return === null || f.return === t)
                  break e;
                f = f.return;
              }
              f.sibling.return = f.return, f = f.sibling;
            }
            t.stateNode = i;
            e: switch (ut(i, u, l), u) {
              case "button":
              case "input":
              case "select":
              case "textarea":
                l = !!l.autoFocus;
                break e;
              case "img":
                l = !0;
                break e;
              default:
                l = !1;
            }
            l && Nn(t);
          }
        }
        return Ue(t), t.subtreeFlags &= -33554433, yc(
          t,
          t.type,
          e === null ? null : e.memoizedProps,
          t.pendingProps,
          n
        ), null;
      case 6:
        if (e && t.stateNode != null)
          e.memoizedProps !== l && Nn(t);
        else {
          if (typeof l != "string" && t.stateNode === null)
            throw Error(c(166));
          if (e = qn.current, sa(t)) {
            if (e = t.stateNode, n = t.memoizedProps, l = null, u = Je, u !== null)
              switch (u.tag) {
                case 27:
                case 5:
                  l = u.memoizedProps;
              }
            e[et] = t, e = !!(e.nodeValue === n || l !== null && l.suppressHydrationWarning === !0 || rp(e.nodeValue, n)), e || $n(t, !0);
          } else
            e = Au(e).createTextNode(
              l
            ), e[et] = t, t.stateNode = e;
        }
        return Ue(t), null;
      case 31:
        if (n = t.memoizedState, e === null || e.memoizedState !== null) {
          if (l = sa(t), n !== null) {
            if (e === null) {
              if (!l) throw Error(c(318));
              if (e = t.memoizedState, e = e !== null ? e.dehydrated : null, !e) throw Error(c(557));
              e[et] = t;
            } else
              Ol(), (t.flags & 128) === 0 && (t.memoizedState = null), t.flags |= 4;
            Ue(t), e = !1;
          } else
            n = wr(), e !== null && e.memoizedState !== null && (e.memoizedState.hydrationErrors = n), e = !0;
          if (!e)
            return t.flags & 256 ? (Rt(t), t) : (Rt(t), null);
          if ((t.flags & 128) !== 0)
            throw Error(c(558));
        }
        return Ue(t), null;
      case 13:
        if (l = t.memoizedState, e === null || e.memoizedState !== null && e.memoizedState.dehydrated !== null) {
          if (u = sa(t), l !== null && l.dehydrated !== null) {
            if (e === null) {
              if (!u) throw Error(c(318));
              if (u = t.memoizedState, u = u !== null ? u.dehydrated : null, !u) throw Error(c(317));
              u[et] = t;
            } else
              Ol(), (t.flags & 128) === 0 && (t.memoizedState = null), t.flags |= 4;
            Ue(t), u = !1;
          } else
            u = wr(), e !== null && e.memoizedState !== null && (e.memoizedState.hydrationErrors = u), u = !0;
          if (!u)
            return t.flags & 256 ? (Rt(t), t) : (Rt(t), null);
        }
        return Rt(t), (t.flags & 128) !== 0 ? (t.lanes = n, t) : (n = l !== null, e = e !== null && e.memoizedState !== null, n && (l = t.child, u = null, l.alternate !== null && l.alternate.memoizedState !== null && l.alternate.memoizedState.cachePool !== null && (u = l.alternate.memoizedState.cachePool.pool), i = null, l.memoizedState !== null && l.memoizedState.cachePool !== null && (i = l.memoizedState.cachePool.pool), i !== u && (l.flags |= 2048)), n !== e && n && (t.child.flags |= 8192), Ki(t, t.updateQueue), Ue(t), null);
      case 4:
        return $l(), e === null && Wc(t.stateNode.containerInfo), t.flags |= 67108864, Ue(t), null;
      case 10:
        return wn(t.type), Ue(t), null;
      case 19:
        if (Xr(t), l = t.memoizedState, l === null) return Ue(t), null;
        if (u = (t.flags & 128) !== 0, i = l.rendering, i === null)
          if (u) bu(l, !1);
          else {
            if (Be !== 0 || e !== null && (e.flags & 128) !== 0)
              for (e = t.child; e !== null; ) {
                if (i = Ai(e), i !== null) {
                  for (t.flags |= 128, bu(l, !1), e = i.updateQueue, t.updateQueue = e, Ki(t, e), t.subtreeFlags = 0, e = n, n = t.child; n !== null; )
                    Hd(n, e), n = n.sibling;
                  return vu(
                    t,
                    lt.current & 1 | 2
                  ), ge && Dn(t, l.treeForkCount), t.child;
                }
                e = e.sibling;
              }
            l.tail !== null && _t() > uo && (t.flags |= 128, u = !0, bu(l, !1), t.lanes = 4194304);
          }
        else {
          if (!u)
            if (e = Ai(i), e !== null) {
              if (t.flags |= 128, u = !0, e = e.updateQueue, t.updateQueue = e, Ki(t, e), bu(l, !0), l.tail === null && l.tailMode !== "collapsed" && l.tailMode !== "visible" && !i.alternate && !ge)
                return Ue(t), null;
            } else
              2 * _t() - l.renderingStartTime > uo && n !== 536870912 && (t.flags |= 128, u = !0, bu(l, !1), t.lanes = 4194304);
          l.isBackwards ? (i.sibling = t.child, t.child = i) : (e = l.last, e !== null ? e.sibling = i : t.child = i, l.last = i);
        }
        if (l.tail !== null) {
          e = l.tail;
          e: {
            for (n = e; n !== null; ) {
              if (n.alternate !== null) {
                n = !1;
                break e;
              }
              n = n.sibling;
            }
            n = !0;
          }
          return l.rendering = e, l.tail = e.sibling, l.renderingStartTime = _t(), e.sibling = null, i = lt.current, i = u ? i & 1 | 2 : i & 1, l.tailMode === "visible" || l.tailMode === "collapsed" || !n || ge ? vu(t, i) : (n = i, Ne(nt, t), Ne(lt, n), ot === null && (ot = t)), ge && Dn(t, l.treeForkCount), e;
        }
        return Ue(t), null;
      case 22:
      case 23:
        return Rt(t), qr(), l = t.memoizedState !== null, e !== null ? e.memoizedState !== null !== l && (t.flags |= 8192) : l && (t.flags |= 8192), l ? (n & 536870912) !== 0 && (t.flags & 128) === 0 && (Ue(t), t.subtreeFlags & 6 && (t.flags |= 8192)) : Ue(t), n = t.updateQueue, n !== null && Ki(t, n.retryQueue), n = null, e !== null && e.memoizedState !== null && e.memoizedState.cachePool !== null && (n = e.memoizedState.cachePool.pool), l = null, t.memoizedState !== null && t.memoizedState.cachePool !== null && (l = t.memoizedState.cachePool.pool), l !== n && (t.flags |= 2048), e !== null && We(Nl), null;
      case 24:
        return n = null, e !== null && (n = e.memoizedState.cache), t.memoizedState.cache !== n && (t.flags |= 2048), wn(Ye), Ue(t), null;
      case 25:
        return null;
      case 30:
        return t.flags |= 33554432, Ue(t), null;
    }
    throw Error(c(156, t.tag));
  }
  function zy(e, t) {
    switch (Dr(t), t.tag) {
      case 1:
        return e = t.flags, e & 65536 ? (t.flags = e & -65537 | 128, t) : null;
      case 3:
        return wn(Ye), $l(), e = t.flags, (e & 65536) !== 0 && (e & 128) === 0 ? (t.flags = e & -65537 | 128, t) : null;
      case 26:
      case 27:
      case 5:
        return ku(t), null;
      case 31:
        if (t.memoizedState !== null) {
          if (Rt(t), t.alternate === null)
            throw Error(c(340));
          Ol();
        }
        return e = t.flags, e & 65536 ? (t.flags = e & -65537 | 128, t) : null;
      case 13:
        if (Rt(t), e = t.memoizedState, e !== null && e.dehydrated !== null) {
          if (t.alternate === null)
            throw Error(c(340));
          Ol();
        }
        return e = t.flags, e & 65536 ? (t.flags = e & -65537 | 128, t) : null;
      case 19:
        return Xr(t), e = t.flags, e & 65536 ? (t.flags = e & -65537 | 128, e = t.memoizedState, e !== null && (e.rendering = null, e.tail = null), t.flags |= 4, t) : null;
      case 4:
        return $l(), null;
      case 10:
        return wn(t.type), null;
      case 22:
      case 23:
        return Rt(t), qr(), e !== null && We(Nl), e = t.flags, e & 65536 ? (t.flags = e & -65537 | 128, t) : null;
      case 24:
        return wn(Ye), null;
      case 25:
        return null;
      default:
        return null;
    }
  }
  function sm(e, t) {
    switch (Dr(t), t.tag) {
      case 3:
        wn(Ye), $l();
        break;
      case 26:
      case 27:
      case 5:
        ku(t);
        break;
      case 4:
        $l();
        break;
      case 31:
        t.memoizedState !== null && Rt(t);
        break;
      case 13:
        Rt(t);
        break;
      case 19:
        Xr(t);
        break;
      case 10:
        wn(t.type);
        break;
      case 22:
      case 23:
        Rt(t), qr(), e !== null && We(Nl);
        break;
      case 24:
        wn(Ye);
    }
  }
  function Cu(e, t) {
    try {
      var n = t.updateQueue, l = n !== null ? n.lastEffect : null;
      if (l !== null) {
        var u = l.next;
        n = u;
        do {
          if ((n.tag & e) === e) {
            l = void 0;
            var i = n.create, f = n.inst;
            l = i(), f.destroy = l;
          }
          n = n.next;
        } while (n !== u);
      }
    } catch (g) {
      Oe(t, t.return, g);
    }
  }
  function ll(e, t, n) {
    try {
      var l = t.updateQueue, u = l !== null ? l.lastEffect : null;
      if (u !== null) {
        var i = u.next;
        l = i;
        do {
          if ((l.tag & e) === e) {
            var f = l.inst, g = f.destroy;
            if (g !== void 0) {
              f.destroy = void 0, u = t;
              var y = n, D = g;
              try {
                D();
              } catch (A) {
                Oe(
                  u,
                  y,
                  A
                );
              }
            }
          }
          l = l.next;
        } while (l !== i);
      }
    } catch (A) {
      Oe(t, t.return, A);
    }
  }
  function fm(e) {
    var t = e.updateQueue;
    if (t !== null) {
      var n = e.stateNode;
      try {
        eg(t, n);
      } catch (l) {
        Oe(e, e.return, l);
      }
    }
  }
  function dm(e, t, n) {
    n.props = Ll(
      e.type,
      e.memoizedProps
    ), n.state = e.memoizedState;
    try {
      n.componentWillUnmount();
    } catch (l) {
      Oe(e, t, l);
    }
  }
  function un(e, t) {
    try {
      var n = e.ref;
      if (n !== null) {
        switch (e.tag) {
          case 26:
          case 27:
          case 5:
            var l = e.stateNode;
            break;
          case 30:
            var u = e.stateNode, i = xn(e.memoizedProps, u);
            (u.ref === null || u.ref.name !== i) && (u.ref = Sp(i)), l = u.ref;
            break;
          case 7:
            if (e.stateNode === null) {
              var f = new zt(e);
              h(
                e.child,
                !1,
                _S,
                f,
                void 0,
                void 0
              ), e.stateNode = f;
            }
            l = e.stateNode;
            break;
          default:
            l = e.stateNode;
        }
        typeof n == "function" ? e.refCleanup = n(l) : n.current = l;
      }
    } catch (g) {
      Oe(e, t, g);
    }
  }
  function at(e, t) {
    var n = e.ref, l = e.refCleanup;
    if (n !== null)
      if (typeof l == "function")
        try {
          l();
        } catch (u) {
          Oe(e, t, u);
        } finally {
          e.refCleanup = null, e = e.alternate, e != null && (e.refCleanup = null);
        }
      else if (typeof n == "function")
        try {
          n(null);
        } catch (u) {
          Oe(e, t, u);
        }
      else n.current = null;
  }
  function $i(e, t) {
    if ((e.tag === 5 || e.tag === 27 || e.tag === 6) && e.alternate === null && t !== null)
      for (var n = 0; n < t.length; n++)
        Rp(
          e.stateNode,
          t[n]
        );
  }
  function gm(e) {
    for (var t = e.return; t !== null && (_c(t) && Rp(e.stateNode, t.stateNode), !Sc(t)); )
      t = t.return;
  }
  function Eu(e) {
    for (var t = e.return; t !== null && (_c(t) && bS(e.stateNode, t.stateNode), !Sc(t)); )
      t = t.return;
  }
  function Sc(e) {
    return e.tag === 5 || e.tag === 3 || e.tag === 27;
  }
  function _c(e) {
    return e && e.tag === 7 && e.stateNode !== null;
  }
  function bc(e) {
    var t = e.type, n = e.memoizedProps, l = e.stateNode;
    try {
      e: switch (t) {
        case "button":
        case "input":
        case "select":
        case "textarea":
          n.autoFocus && l.focus();
          break e;
        case "img":
          n.src ? l.src = n.src : n.srcSet && (l.srcset = n.srcSet);
      }
    } catch (u) {
      Oe(e, e.return, u);
    }
  }
  function Cc(e, t, n) {
    try {
      var l = e.stateNode;
      nS(l, e.type, n, t), l[gt] = t;
    } catch (u) {
      Oe(e, e.return, u);
    }
  }
  function mm(e) {
    return e.tag === 5 || e.tag === 3 || e.tag === 26 || e.tag === 27 && sl(e.type) || e.tag === 4;
  }
  function Ec(e) {
    e: for (; ; ) {
      for (; e.sibling === null; ) {
        if (e.return === null || mm(e.return)) return null;
        e = e.return;
      }
      for (e.sibling.return = e.return, e = e.sibling; e.tag !== 5 && e.tag !== 6 && e.tag !== 18; ) {
        if (e.tag === 27 && sl(e.type) || e.flags & 2 || e.child === null || e.tag === 4) continue e;
        e.child.return = e, e = e.child;
      }
      if (!(e.flags & 2)) return e.stateNode;
    }
  }
  function xc(e, t, n, l) {
    var u = e.tag;
    if (u === 5 || u === 6)
      u = e.stateNode, t ? (n.nodeType === 9 ? n.body : n.nodeName === "HTML" ? n.ownerDocument.body : n).insertBefore(u, t) : (t = n.nodeType === 9 ? n.body : n.nodeName === "HTML" ? n.ownerDocument.body : n, t.appendChild(u), n = n._reactRootContainer, n != null || t.onclick !== null || (t.onclick = nn)), $i(e, l), Ce = !0;
    else if (u !== 4 && (u === 27 && ($i(e, l), l = null, sl(e.type) && (n = e.stateNode, t = null)), e = e.child, e !== null))
      for (xc(
        e,
        t,
        n,
        l
      ), e = e.sibling; e !== null; )
        xc(
          e,
          t,
          n,
          l
        ), e = e.sibling;
  }
  function Ii(e, t, n, l) {
    var u = e.tag;
    if (u === 5 || u === 6)
      u = e.stateNode, t ? n.insertBefore(u, t) : n.appendChild(u), $i(e, l), Ce = !0;
    else if (u !== 4 && (u === 27 && ($i(e, l), l = null, sl(e.type) && (n = e.stateNode)), e = e.child, e !== null))
      for (Ii(
        e,
        t,
        n,
        l
      ), e = e.sibling; e !== null; )
        Ii(
          e,
          t,
          n,
          l
        ), e = e.sibling;
  }
  function pm(e) {
    var t = e.stateNode, n = e.memoizedProps;
    try {
      for (var l = e.type, u = t.attributes; u.length; )
        t.removeAttributeNode(u[0]);
      ut(t, l, n), t[et] = e, t[gt] = n;
    } catch (i) {
      Oe(e, e.return, i);
    }
  }
  var Ji = !1, Tt = null;
  function vm(e) {
    (e.tag === 30 || (e.subtreeFlags & 33554432) !== 0) && (Ji = !0);
  }
  var on = null;
  function hm() {
    var e = on;
    return on = null, e;
  }
  var pt = 0;
  function ya(e, t, n, l, u) {
    return pt = 0, ym(
      e.child,
      t,
      n,
      l,
      u
    );
  }
  function ym(e, t, n, l, u) {
    for (var i = !1; e !== null; ) {
      if (e.tag === 5) {
        var f = e.stateNode;
        if (l !== null) {
          var g = os(f);
          l.push(g), g.view && (i = !0);
        } else
          i || os(f).view && (i = !0);
        Ji = !0, hp(
          f,
          pt === 0 ? t : t + "_" + pt,
          n
        ), pt++;
      } else (e.tag !== 22 || e.memoizedState === null) && (e.tag === 30 && u || ym(
        e.child,
        t,
        n,
        l,
        u
      ) && (i = !0));
      e = e.sibling;
    }
    return i;
  }
  function rn(e, t) {
    for (; e !== null; )
      e.tag === 5 ? yp(e.stateNode, e.memoizedProps) : (e.tag !== 22 || e.memoizedState === null) && (e.tag === 30 && t || rn(
        e.child,
        t
      )), e = e.sibling;
  }
  function Pi(e) {
    if ((e.subtreeFlags & 18874368) !== 0)
      for (e = e.child; e !== null; ) {
        if ((e.tag !== 22 || e.memoizedState === null) && (Pi(e), e.tag === 30 && (e.flags & 18874368) !== 0 && e.stateNode.paired)) {
          var t = e.memoizedProps;
          if (t.name == null || t.name === "auto")
            throw Error(c(544));
          var n = t.name;
          t = Rn(t.default, t.share), t !== "none" && (ya(
            e,
            n,
            t,
            null,
            !1
          ) || rn(e.child, !1));
        }
        e = e.sibling;
      }
  }
  function Rc(e, t) {
    if (e.tag === 30) {
      var n = e.stateNode, l = e.memoizedProps, u = xn(l, n), i = Rn(
        l.default,
        n.paired ? l.share : l.enter
      );
      i !== "none" ? ya(e, u, i, null, !1) ? (Pi(e), n.paired || t || Ta(e, l.onEnter)) : rn(e.child, !1) : Pi(e);
    } else if ((e.subtreeFlags & 33554432) !== 0)
      for (e = e.child; e !== null; )
        Rc(e, t), e = e.sibling;
    else Pi(e);
  }
  function Tc(e) {
    if (Tt !== null && Tt.size !== 0) {
      var t = Tt;
      if ((e.subtreeFlags & 18874368) !== 0)
        for (e = e.child; e !== null; ) {
          if (e.tag !== 22 || e.memoizedState === null) {
            if (e.tag === 30 && (e.flags & 18874368) !== 0) {
              var n = e.memoizedProps, l = n.name;
              if (l != null && l !== "auto") {
                var u = t.get(l);
                if (u !== void 0) {
                  var i = Rn(
                    n.default,
                    n.share
                  );
                  if (i !== "none" && (ya(
                    e,
                    l,
                    i,
                    null,
                    !1
                  ) ? (i = e.stateNode, u.paired = i, i.paired = u, Ta(e, n.onShare)) : rn(e.child, !1)), t.delete(l), t.size === 0) break;
                }
              }
            }
            Tc(e);
          }
          e = e.sibling;
        }
    }
  }
  function Dc(e) {
    if (e.tag === 30) {
      var t = e.memoizedProps, n = xn(t, e.stateNode), l = Tt !== null ? Tt.get(n) : void 0, u = Rn(
        t.default,
        l !== void 0 ? t.share : t.exit
      );
      u !== "none" && (ya(e, n, u, null, !1) ? l !== void 0 ? (u = e.stateNode, l.paired = u, u.paired = l, Tt.delete(n), Ta(e, t.onShare)) : Ta(e, t.onExit) : rn(e.child, !1)), Tt !== null && Tc(e);
    } else if ((e.subtreeFlags & 33554432) !== 0)
      for (e = e.child; e !== null; )
        Dc(e), e = e.sibling;
    else
      Tt !== null && Tc(e);
  }
  function Sm(e) {
    for (e = e.child; e !== null; ) {
      if (e.tag === 30) {
        var t = e.memoizedProps, n = xn(t, e.stateNode);
        t = Rn(t.default, t.update), e.flags &= -5, t !== "none" && ya(
          e,
          n,
          t,
          e.memoizedState = [],
          !1
        );
      } else
        (e.subtreeFlags & 33554432) !== 0 && Sm(e);
      e = e.sibling;
    }
  }
  function Oc(e) {
    if ((e.subtreeFlags & 18874368) !== 0)
      for (e = e.child; e !== null; ) {
        if (e.tag !== 22 || e.memoizedState === null) {
          if (e.tag === 30 && (e.flags & 18874368) !== 0) {
            var t = e.stateNode;
            t.paired !== null && (t.paired = null, rn(e.child, !1));
          }
          Oc(e);
        }
        e = e.sibling;
      }
  }
  function ki(e) {
    if (e.tag === 30)
      e.stateNode.paired = null, rn(e.child, !1), Oc(e);
    else if ((e.subtreeFlags & 33554432) !== 0)
      for (e = e.child; e !== null; )
        ki(e), e = e.sibling;
    else Oc(e);
  }
  function _m(e) {
    for (e = e.child; e !== null; )
      e.tag === 30 ? rn(e.child, !1) : (e.subtreeFlags & 33554432) !== 0 && _m(e), e = e.sibling;
  }
  function wc(e, t, n, l, u, i, f) {
    for (var g = !1; t !== null; ) {
      if (t.tag === 5) {
        var y = t.stateNode;
        if (i !== null && pt < i.length) {
          var D = i[pt], A = os(y);
          (D.view || A.view) && (g = !0);
          var H;
          if (H = (e.flags & 4) === 0)
            if (A.clip) H = !0;
            else {
              H = D.rect;
              var R = A.rect;
              H = H.y !== R.y || H.x !== R.x || H.height !== R.height || H.width !== R.width;
            }
          H && (e.flags |= 4), A.abs ? A = !D.abs : (D = D.rect, A = A.rect, A = D.height !== A.height || D.width !== A.width), A && (e.flags |= 32);
        } else e.flags |= 32;
        (e.flags & 4) !== 0 && hp(
          y,
          pt === 0 ? n : n + "_" + pt,
          u
        ), g && (e.flags & 4) !== 0 || (on === null && (on = []), on.push(
          y,
          pt === 0 ? l : l + "_" + pt,
          t.memoizedProps
        )), pt++;
      } else (t.tag !== 22 || t.memoizedState === null) && (t.tag === 30 && f ? e.flags |= t.flags & 32 : wc(
        e,
        t.child,
        n,
        l,
        u,
        i,
        f
      ) && (g = !0));
      t = t.sibling;
    }
    return g;
  }
  function bm(e, t) {
    for (e = e.child; e !== null; ) {
      if (e.tag === 30) {
        var n = e.memoizedProps, l = e.stateNode, u = xn(n, l), i = Rn(n.default, n.update), f;
        f = e.memoizedState, e.memoizedState = null, l = e;
        var g = e.child;
        pt = 0, u = wc(
          l,
          g,
          u,
          u,
          i,
          f,
          !1
        ), (e.flags & 4) !== 0 && u && Ta(e, n.onUpdate);
      } else
        (e.subtreeFlags & 33554432) !== 0 && bm(e);
      e = e.sibling;
    }
  }
  var Pe = !1, Te = !1, cn = !1, zc = !1, Cm = typeof WeakSet == "function" ? WeakSet : Set, ke = null, sn = !1, xu = !1, Wi = !1, Mc = !1;
  function My(e, t, n) {
    if (e = e.containerInfo, ns = Ha, e = Td(e), hr(e)) {
      if ("selectionStart" in e)
        var l = {
          start: e.selectionStart,
          end: e.selectionEnd
        };
      else
        e: {
          l = (l = e.ownerDocument) && l.defaultView || window;
          var u = l.getSelection && l.getSelection();
          if (u && u.rangeCount !== 0) {
            l = u.anchorNode;
            var i = u.anchorOffset, f = u.focusNode;
            u = u.focusOffset;
            try {
              l.nodeType, f.nodeType;
            } catch {
              l = null;
              break e;
            }
            var g = 0, y = -1, D = -1, A = 0, H = 0, R = e, M = null;
            t: for (; ; ) {
              for (var Y; R !== l || i !== 0 && R.nodeType !== 3 || (y = g + i), R !== f || u !== 0 && R.nodeType !== 3 || (D = g + u), R.nodeType === 3 && (g += R.nodeValue.length), (Y = R.firstChild) !== null; )
                M = R, R = Y;
              for (; ; ) {
                if (R === e) break t;
                if (M === l && ++A === i && (y = g), M === f && ++H === u && (D = g), (Y = R.nextSibling) !== null) break;
                R = M, M = R.parentNode;
              }
              R = Y;
            }
            l = y === -1 || D === -1 ? null : { start: y, end: D };
          } else l = null;
        }
      l = l || { start: 0, end: 0 };
    } else l = null;
    for (ls = { focusedElem: e, selectionRange: l }, Ha = !1, n = (n & 335544064) === n, ke = t, t = n ? 9270 : 1024; ke !== null; ) {
      if (e = ke, n && (l = e.deletions, l !== null))
        for (i = 0; i < l.length; i++)
          n && Dc(l[i]);
      if (e.alternate === null && (e.flags & 2) !== 0)
        n && vm(e), eo(n);
      else {
        if (e.tag === 22) {
          if (l = e.alternate, e.memoizedState !== null) {
            l !== null && l.memoizedState === null && n && Dc(l), eo(n);
            continue;
          } else if (l !== null && l.memoizedState !== null) {
            n && vm(e), eo(n);
            continue;
          }
        }
        l = e.child, (e.subtreeFlags & t) !== 0 && l !== null ? (l.return = e, ke = l) : (n && Sm(e), eo(n));
      }
    }
    Tt = null;
  }
  function eo(e) {
    for (; ke !== null; ) {
      var t = ke, n = e, l = t.alternate, u = t.flags;
      switch (t.tag) {
        case 0:
        case 11:
        case 15:
          break;
        case 1:
          if ((u & 1024) !== 0 && l !== null) {
            n = void 0, u = l.memoizedProps, l = l.memoizedState;
            var i = t.stateNode;
            try {
              var f = Ll(
                t.type,
                u
              );
              n = i.getSnapshotBeforeUpdate(
                f,
                l
              ), i.__reactInternalSnapshotBeforeUpdate = n;
            } catch (g) {
              Oe(t, t.return, g);
            }
          }
          break;
        case 3:
          if ((u & 1024) !== 0) {
            if (l = t.stateNode.containerInfo, n = l.nodeType, n === 9)
              ss(l);
            else if (n === 1)
              switch (l.nodeName) {
                case "HEAD":
                case "HTML":
                case "BODY":
                  ss(l);
                  break;
                default:
                  l.textContent = "";
              }
          }
          break;
        case 5:
        case 26:
        case 27:
        case 6:
        case 4:
        case 17:
          break;
        case 30:
          n && l !== null && (n = xn(
            l.memoizedProps,
            l.stateNode
          ), u = t.memoizedProps, u = Rn(u.default, u.update), u !== "none" && ya(
            l,
            n,
            u,
            l.memoizedState = [],
            !0
          ));
          break;
        default:
          if ((u & 1024) !== 0) throw Error(c(163));
      }
      if (l = t.sibling, l !== null) {
        l.return = t.return, ke = l;
        break;
      }
      ke = t.return;
    }
  }
  function Em(e, t, n) {
    var l = n.flags;
    switch (n.tag) {
      case 0:
      case 11:
      case 15:
        fn(e, n), l & 4 && Cu(5, n);
        break;
      case 1:
        if (fn(e, n), l & 4)
          if (e = n.stateNode, t === null)
            try {
              e.componentDidMount();
            } catch (f) {
              Oe(n, n.return, f);
            }
          else {
            var u = Ll(
              n.type,
              t.memoizedProps
            );
            t = t.memoizedState;
            try {
              e.componentDidUpdate(
                u,
                t,
                e.__reactInternalSnapshotBeforeUpdate
              );
            } catch (f) {
              Oe(
                n,
                n.return,
                f
              );
            }
          }
        l & 64 && fm(n), l & 512 && un(n, n.return);
        break;
      case 3:
        if (fn(e, n), l & 64 && (e = n.updateQueue, e !== null)) {
          if (t = null, n.child !== null)
            switch (n.child.tag) {
              case 27:
              case 5:
                t = n.child.stateNode;
                break;
              case 1:
                t = n.child.stateNode;
            }
          try {
            eg(e, t);
          } catch (f) {
            Oe(n, n.return, f);
          }
        }
        break;
      case 27:
        t === null && l & 4 && pm(n);
      case 26:
      case 5:
        fn(e, n), t === null && l & 4 && bc(n), l & 512 && un(n, n.return);
        break;
      case 12:
        fn(e, n);
        break;
      case 31:
        fn(e, n), l & 4 && Dm(e, n);
        break;
      case 13:
        fn(e, n), l & 4 && Om(e, n), l & 64 && (e = n.memoizedState, e !== null && (e = e.dehydrated, e !== null && (n = Xy.bind(
          null,
          n
        ), xS(e, n))));
        break;
      case 22:
        if (l = n.memoizedState !== null || Pe, !l) {
          var i = t !== null && t.memoizedState !== null || Te;
          t = Pe, u = Te, Pe = l, (Te = i) && !u ? (l = 2, (n.subtreeFlags & 8772) !== 0 && (l |= 1), Kt(
            e,
            n,
            l
          )) : fn(e, n), Pe = t, Te = u;
        }
        break;
      case 30:
        fn(e, n), l & 512 && un(n, n.return);
        break;
      case 7:
        l & 512 && un(n, n.return);
      default:
        fn(e, n);
    }
  }
  function Ac(e, t) {
    for (e = e.child; e !== null; )
      xm(e, t), e = e.sibling;
  }
  function xm(e, t) {
    switch (e.tag) {
      case 5:
      case 26:
        try {
          var n = e.stateNode;
          if (t) {
            var l = n.style;
            typeof l.setProperty == "function" ? l.setProperty("display", "none", "important") : l.display = "none";
          } else {
            var u = e.stateNode, i = e.memoizedProps.style, f = i != null && i.hasOwnProperty("display") ? i.display : null;
            u.style.display = f == null || typeof f == "boolean" ? "" : ("" + f).trim();
          }
        } catch (y) {
          Oe(e, e.return, y);
        }
        Nc(e, t);
        break;
      case 6:
        try {
          e.stateNode.nodeValue = t ? "" : e.memoizedProps, Ce = !0;
        } catch (y) {
          Oe(e, e.return, y);
        }
        break;
      case 18:
        try {
          var g = e.stateNode;
          t ? vp(g, !0) : vp(e.stateNode, !1);
        } catch (y) {
          Oe(e, e.return, y);
        }
        break;
      case 22:
      case 23:
        e.memoizedState === null && Ac(e, t);
        break;
      default:
        Ac(e, t);
    }
  }
  function Nc(e, t) {
    if (e.subtreeFlags & 67108864)
      for (e = e.child; e !== null; ) {
        e: {
          var n = e, l = t;
          switch (n.tag) {
            case 4:
              xm(n, l);
              break e;
            case 22:
              n.memoizedState === null && Nc(n, l);
              break e;
            default:
              Nc(n, l);
          }
        }
        e = e.sibling;
      }
  }
  function Rm(e) {
    var t = e.alternate;
    t !== null && (e.alternate = null, Rm(t)), e.child = null, e.deletions = null, e.sibling = null, e.tag === 5 && (t = e.stateNode, t !== null && ui(t)), e.stateNode = null, e.return = null, e.dependencies = null, e.memoizedProps = null, e.memoizedState = null, e.pendingProps = null, e.stateNode = null, e.updateQueue = null;
  }
  var He = null, vt = !1;
  function Ft(e, t, n) {
    for (n = n.child; n !== null; )
      Tm(e, t, n), n = n.sibling;
  }
  function Tm(e, t, n) {
    if (bt && typeof bt.onCommitFiberUnmount == "function")
      try {
        bt.onCommitFiberUnmount(Ka, n);
      } catch {
      }
    switch (n.tag) {
      case 26:
        Te || at(n, t), Ft(
          e,
          t,
          n
        ), n.memoizedState ? n.memoizedState.count-- : n.stateNode && !Te && (n = n.stateNode, n.parentNode.removeChild(n));
        break;
      case 27:
        Te || at(n, t), Eu(n);
        var l = He, u = vt;
        sl(n.type) && (He = n.stateNode, vt = !1), Ft(
          e,
          t,
          n
        ), zp(
          n.stateNode,
          n.type,
          n.memoizedProps
        ), He = l, vt = u;
        break;
      case 5:
        Te || at(n, t), Eu(n);
      case 6:
        if (n.tag === 6 && Eu(n), l = He, u = vt, He = null, Ft(
          e,
          t,
          n
        ), He = l, vt = u, He !== null)
          if (vt)
            try {
              (He.nodeType === 9 ? He.body : He.nodeName === "HTML" ? He.ownerDocument.body : He).removeChild(n.stateNode), Ce = !0;
            } catch (i) {
              Oe(
                n,
                t,
                i
              );
            }
          else
            try {
              He.removeChild(n.stateNode), Ce = !0;
            } catch (i) {
              Oe(
                n,
                t,
                i
              );
            }
        break;
      case 18:
        He !== null && (vt ? (e = He, pp(
          e.nodeType === 9 ? e.body : e.nodeName === "HTML" ? e.ownerDocument.body : e,
          n.stateNode
        ), Va(e)) : pp(He, n.stateNode));
        break;
      case 4:
        l = He, u = vt, He = n.stateNode.containerInfo, vt = !0, Ft(
          e,
          t,
          n
        ), He = l, vt = u;
        break;
      case 0:
      case 11:
      case 14:
      case 15:
        ll(2, n, t), Te || ll(4, n, t), Ft(
          e,
          t,
          n
        );
        break;
      case 1:
        Te || (at(n, t), l = n.stateNode, typeof l.componentWillUnmount == "function" && dm(
          n,
          t,
          l
        )), Ft(
          e,
          t,
          n
        );
        break;
      case 21:
        Ft(
          e,
          t,
          n
        );
        break;
      case 22:
        Te = (l = Te) || n.memoizedState !== null, Ft(
          e,
          t,
          n
        ), Te = l;
        break;
      case 30:
        at(n, t), Ft(
          e,
          t,
          n
        );
        break;
      case 7:
        Te || at(n, t), Ft(
          e,
          t,
          n
        );
        break;
      default:
        Ft(
          e,
          t,
          n
        );
    }
  }
  function Dm(e, t) {
    if (t.memoizedState === null && (e = t.alternate, e !== null && (e = e.memoizedState, e !== null))) {
      e = e.dehydrated;
      try {
        Va(e);
      } catch (n) {
        Oe(t, t.return, n);
      }
    }
  }
  function Om(e, t) {
    if (t.memoizedState === null && (e = t.alternate, e !== null && (e = e.memoizedState, e !== null && (e = e.dehydrated, e !== null))))
      try {
        Va(e);
      } catch (n) {
        Oe(t, t.return, n);
      }
  }
  function Ay(e) {
    switch (e.tag) {
      case 31:
      case 13:
      case 19:
        var t = e.stateNode;
        return t === null && (t = e.stateNode = new Cm()), t;
      case 22:
        return e = e.stateNode, t = e._retryCache, t === null && (t = e._retryCache = new Cm()), t;
      default:
        throw Error(c(435, e.tag));
    }
  }
  function to(e, t) {
    var n = Ay(e);
    t.forEach(function(l) {
      if (!n.has(l)) {
        n.add(l);
        var u = Qy.bind(null, e, l);
        l.then(u, u);
      }
    });
  }
  function ft(e, t, n) {
    var l = t.deletions;
    if (l !== null)
      for (var u = 0; u < l.length; u++) {
        var i = l[u], f = e, g = t, y = g;
        e: for (; y !== null; ) {
          switch (y.tag) {
            case 27:
              if (sl(y.type)) {
                He = y.stateNode, vt = !1;
                break e;
              }
              break;
            case 5:
              He = y.stateNode, vt = !1;
              break e;
            case 3:
            case 4:
              He = y.stateNode.containerInfo, vt = !0;
              break e;
          }
          y = y.return;
        }
        if (He === null) throw Error(c(160));
        Tm(f, g, i), He = null, vt = !1, f = i.alternate, f !== null && (f.return = null), i.return = null;
      }
    if (t.subtreeFlags & 13886)
      for (t = t.child; t !== null; )
        wm(t, e, n), t = t.sibling;
  }
  var Zt = null;
  function wm(e, t, n) {
    var l = e.alternate, u = e.flags;
    switch (e.tag) {
      case 0:
      case 11:
      case 14:
      case 15:
        if (u & 4 && (l = e.updateQueue, l = l !== null ? l.events : null, l !== null))
          for (var i = 0; i < l.length; i++) {
            var f = l[i];
            f.ref.impl = f.nextImpl;
          }
        ft(t, e, n), dt(e), u & 4 && (ll(3, e, e.return), Cu(3, e), ll(5, e, e.return));
        break;
      case 1:
        ft(t, e, n), dt(e), u & 512 && (Te || l === null || at(l, l.return)), u & 64 && Pe && (e = e.updateQueue, e !== null && (t = e.callbacks, t !== null && (n = e.shared.hiddenCallbacks, e.shared.hiddenCallbacks = n === null ? t : n.concat(t))));
        break;
      case 26:
        if (i = Zt, ft(t, e, n), dt(e), u & 512 && (Te || l === null || at(l, l.return)), u & 4)
          if (u = l !== null ? l.memoizedState : null, n = e.memoizedState, l === null)
            if (n === null)
              if (e.stateNode === null)
                if (Pe)
                  e.stateNode = dp(
                    e.type,
                    e.memoizedProps,
                    t.containerInfo,
                    e
                  );
                else {
                  e: {
                    t = e.type, n = e.memoizedProps, u = i.ownerDocument || i;
                    t: switch (t) {
                      case "title":
                        l = u.getElementsByTagName("title")[0], (!l || l[Ja] || l[et] || l.namespaceURI === "http://www.w3.org/2000/svg" || l.hasAttribute("itemprop")) && (l = u.createElement(t), u.head.insertBefore(
                          l,
                          u.querySelector("head > title")
                        )), ut(l, t, n), l[et] = e, Ie(l), t = l;
                        break e;
                      case "link":
                        if (i = Hp(
                          "link",
                          "href",
                          u
                        ).get(t + (n.href || ""))) {
                          for (f = 0; f < i.length; f++)
                            if (l = i[f], l.getAttribute("href") === (n.href == null || n.href === "" ? null : n.href) && l.getAttribute("rel") === (n.rel == null ? null : n.rel) && l.getAttribute("title") === (n.title == null ? null : n.title) && l.getAttribute("crossorigin") === (n.crossOrigin == null ? null : n.crossOrigin)) {
                              i.splice(f, 1);
                              break t;
                            }
                        }
                        l = u.createElement(t), ut(l, t, n), u.head.appendChild(l);
                        break;
                      case "meta":
                        if (i = Hp(
                          "meta",
                          "content",
                          u
                        ).get(t + (n.content || ""))) {
                          for (f = 0; f < i.length; f++)
                            if (l = i[f], l.getAttribute("content") === (n.content == null ? null : "" + n.content) && l.getAttribute("name") === (n.name == null ? null : n.name) && l.getAttribute("property") === (n.property == null ? null : n.property) && l.getAttribute("http-equiv") === (n.httpEquiv == null ? null : n.httpEquiv) && l.getAttribute("charset") === (n.charSet == null ? null : n.charSet)) {
                              i.splice(f, 1);
                              break t;
                            }
                        }
                        l = u.createElement(t), ut(l, t, n), u.head.appendChild(l);
                        break;
                      default:
                        throw Error(c(468, t));
                    }
                    l[et] = e, Ie(l), t = l;
                  }
                  e.stateNode = t;
                }
              else
                Pe || hs(i, e.type, e.stateNode);
            else
              e.stateNode = Up(
                i,
                n,
                e.memoizedProps
              );
          else
            u !== n ? (u === null ? (t = l.stateNode, t === null || Te || t.parentNode.removeChild(t)) : u.count--, n === null ? Pe || hs(i, e.type, e.stateNode) : Up(i, n, e.memoizedProps)) : n === null && e.stateNode !== null && Cc(
              e,
              e.memoizedProps,
              l.memoizedProps
            );
        break;
      case 27:
        ft(t, e, n), dt(e), u & 512 && (Te || l === null || at(l, l.return)), l !== null && u & 4 && Cc(
          e,
          e.memoizedProps,
          l.memoizedProps
        );
        break;
      case 5:
        if (i = cn, cn = !1, ft(t, e, n), cn = i, dt(e), u & 512 && (Te || l === null || at(l, l.return)), e.flags & 32) {
          t = e.stateNode;
          try {
            ea(t, ""), Ce = !0;
          } catch (A) {
            Oe(e, e.return, A);
          }
        }
        u & 4 && e.stateNode != null && (t = e.memoizedProps, Cc(
          e,
          t,
          l !== null ? l.memoizedProps : t
        )), u & 1024 && (zc = !0);
        break;
      case 6:
        if (ft(t, e, n), dt(e), u & 4) {
          if (e.stateNode === null)
            throw Error(c(162));
          t = e.memoizedProps, n = e.stateNode;
          try {
            n.nodeValue = t, Ce = !0;
          } catch (A) {
            Oe(e, e.return, A);
          }
        }
        break;
      case 3:
        if (Ce = !1, ho = null, i = Zt, Zt = Nu(t.containerInfo), ft(t, e, n), Zt = i, dt(e), u & 4 && l !== null && l.memoizedState.isDehydrated)
          try {
            Va(t.containerInfo);
          } catch (A) {
            Oe(e, e.return, A);
          }
        zc && (zc = !1, zm(e)), Ce = !1;
        break;
      case 4:
        u = cn, cn = Pe, l = Jf(), i = Zt, Zt = Nu(
          e.stateNode.containerInfo
        ), ft(t, e, n), dt(e), Zt = i, Ce && xu && (Wi = !0), Ce = l, cn = u;
        break;
      case 12:
        ft(t, e, n), dt(e);
        break;
      case 31:
        ft(t, e, n), dt(e), u & 4 && (t = e.updateQueue, t !== null && (e.updateQueue = null, to(e, t)));
        break;
      case 13:
        ft(t, e, n), dt(e), e.child.flags & 8192 && e.memoizedState !== null != (l !== null && l.memoizedState !== null) && (ao = _t()), u & 4 && (t = e.updateQueue, t !== null && (e.updateQueue = null, to(e, t)));
        break;
      case 22:
        i = e.memoizedState !== null, f = l !== null && l.memoizedState !== null;
        var g = Pe, y = Te, D = cn;
        Pe = g || i, cn = D || i, Te = y || f, ft(t, e, n), Te = y, cn = D, Pe = g, dt(e), u & 8192 && (t = e.stateNode, t._visibility = i ? t._visibility & -2 : t._visibility | 1, !i || l === null || f || Pe || Te || (t = f || Te, n = Pe, l = Te, Pe = i || Pe, Te = t, al(e, 2), Pe = n, Te = l), !i && cn || Ac(e, i)), u & 4 && (t = e.updateQueue, t !== null && (n = t.retryQueue, n !== null && (t.retryQueue = null, to(e, n))));
        break;
      case 19:
        ft(t, e, n), dt(e), u & 4 && (t = e.updateQueue, t !== null && (e.updateQueue = null, to(e, t)));
        break;
      case 30:
        u & 512 && (Te || l === null || at(l, l.return)), u = Jf(), i = xu, f = (n & 335544064) === n, g = e.memoizedProps, xu = f && Rn(
          g.default,
          g.update
        ) !== "none", ft(t, e, n), dt(e), f && l !== null && Ce && (e.flags |= 4), xu = i, Ce = u;
        break;
      case 21:
        break;
      case 7:
        u & 512 && (Te || l === null || at(l, l.return)), l && l.stateNode !== null && (l.stateNode._fragmentFiber = e);
      default:
        ft(t, e, n), dt(e);
    }
  }
  function dt(e) {
    var t = e.flags;
    if (t & 2) {
      try {
        for (var n, l = e.return; l !== null; ) {
          if (mm(l)) {
            n = l;
            break;
          }
          l = l.return;
        }
        l = null;
        for (var u = e.return; u !== null; ) {
          if (_c(u)) {
            var i = u.stateNode;
            l === null ? l = [i] : l.push(i);
          }
          if (Sc(u)) break;
          u = u.return;
        }
        var f = l;
        if (n == null) throw Error(c(160));
        switch (n.tag) {
          case 27:
            var g = n.stateNode, y = Ec(e);
            Ii(
              e,
              y,
              g,
              f
            );
            break;
          case 5:
            var D = n.stateNode;
            n.flags & 32 && (ea(D, ""), n.flags &= -33);
            var A = Ec(e);
            Ii(
              e,
              A,
              D,
              f
            );
            break;
          case 3:
          case 4:
            var H = n.stateNode.containerInfo, R = Ec(e);
            xc(
              e,
              R,
              H,
              f
            );
            break;
          default:
            throw Error(c(161));
        }
      } catch (M) {
        Oe(e, e.return, M);
      }
      e.flags &= -3;
    }
    t & 4096 && (e.flags &= -4097);
  }
  function zm(e) {
    if (e.subtreeFlags & 1024)
      for (e = e.child; e !== null; ) {
        var t = e;
        zm(t), t.tag === 5 && t.flags & 1024 && (t = t.stateNode, Ha = !0, t.reset(), Ha = !1), e = e.sibling;
      }
  }
  function Sa(e, t) {
    if (t.subtreeFlags & 9270)
      for (t = t.child; t !== null; )
        Mm(t, e), t = t.sibling;
    else bm(t);
  }
  function Mm(e, t) {
    var n = e.alternate;
    if (n === null) Rc(e, !1);
    else
      switch (e.tag) {
        case 3:
          if (Mc = sn = !1, hm(), Sa(t, e), !sn && !Wi) {
            if (e = on, e !== null)
              for (var l = 0; l < e.length; l += 3) {
                n = e[l];
                var u = e[l + 1];
                yp(n, e[l + 2]), n = n.ownerDocument.documentElement, n !== null && n.animate(
                  { opacity: [0, 0], pointerEvents: ["none", "none"] },
                  {
                    duration: 0,
                    fill: "forwards",
                    pseudoElement: "::view-transition-group(" + u + ")"
                  }
                );
              }
            e = t.containerInfo, e = e.nodeType === 9 ? e.documentElement : e.ownerDocument.documentElement, e !== null && e.style.viewTransitionName === "" && (e.style.viewTransitionName = "none", e.animate(
              { opacity: [0, 0], pointerEvents: ["none", "none"] },
              {
                duration: 0,
                fill: "forwards",
                pseudoElement: "::view-transition-group(root)"
              }
            ), e.animate(
              { width: [0, 0], height: [0, 0] },
              {
                duration: 0,
                fill: "forwards",
                pseudoElement: "::view-transition"
              }
            )), Mc = !0;
          }
          on = null;
          break;
        case 5:
          Sa(t, e);
          break;
        case 4:
          l = sn, sn = !1, Sa(t, e), sn && (Wi = !0), sn = l;
          break;
        case 22:
          e.memoizedState === null && (n.memoizedState !== null ? Rc(e, !1) : Sa(t, e));
          break;
        case 30:
          l = sn, u = hm(), sn = !1, Sa(t, e), sn && (e.flags |= 4);
          var i = e.memoizedProps, f = e.stateNode;
          t = xn(i, f), f = xn(n.memoizedProps, f);
          var g = Rn(i.default, i.update);
          g === "none" ? t = !1 : (i = n.memoizedState, n.memoizedState = null, n = e.child, pt = 0, t = wc(
            e,
            n,
            t,
            f,
            g,
            i,
            !0
          ), pt !== (i === null ? 0 : i.length) && (e.flags |= 32)), (e.flags & 4) !== 0 && t ? (Ta(
            e,
            e.memoizedProps.onUpdate
          ), on = u) : u !== null && (u.push.apply(u, on), on = u), sn = (e.flags & 32) !== 0 ? !0 : l;
          break;
        default:
          Sa(t, e);
      }
  }
  function fn(e, t) {
    if (t.subtreeFlags & 8772)
      for (t = t.child; t !== null; )
        Em(e, t.alternate, t), t = t.sibling;
  }
  function al(e, t) {
    for (e = e.child; e !== null; ) {
      var n = e, l = t;
      switch (n.tag) {
        case 0:
        case 11:
        case 14:
        case 15:
          ll(4, n, n.return), al(
            n,
            l
          );
          break;
        case 1:
          at(n, n.return);
          var u = n.stateNode;
          typeof u.componentWillUnmount == "function" && dm(
            n,
            n.return,
            u
          ), al(
            n,
            l
          );
          break;
        case 27:
          (l & 2) !== 0 && zp(
            n.stateNode,
            n.type,
            n.memoizedProps
          );
        case 5:
          at(n, n.return), n.tag !== 5 && n.tag !== 27 || Eu(n), al(
            n,
            l
          );
          break;
        case 6:
          Eu(n);
          break;
        case 26:
          at(n, n.return), u = n.stateNode, n.memoizedState !== null || u === null || Te || u.parentNode.removeChild(u), al(
            n,
            l
          );
          break;
        case 22:
          n.memoizedState === null && al(
            n,
            l
          );
          break;
        case 30:
          at(n, n.return), al(
            n,
            l
          );
          break;
        case 7:
          at(n, n.return);
        default:
          al(
            n,
            l
          );
      }
      e = e.sibling;
    }
  }
  function Kt(e, t, n) {
    for (n = (t.subtreeFlags & 8772) !== 0 ? n : n & -2, t = t.child; t !== null; ) {
      var l = t.alternate, u = e, i = t, f = i.flags, g = (n & 1) !== 0;
      switch (i.tag) {
        case 0:
        case 11:
        case 15:
          Kt(
            u,
            i,
            n
          ), Cu(4, i);
          break;
        case 1:
          if (Kt(
            u,
            i,
            n
          ), l = i, u = l.stateNode, typeof u.componentDidMount == "function")
            try {
              u.componentDidMount();
            } catch (A) {
              Oe(l, l.return, A);
            }
          if (l = i, u = l.updateQueue, u !== null) {
            var y = l.stateNode;
            try {
              var D = u.shared.hiddenCallbacks;
              if (D !== null)
                for (u.shared.hiddenCallbacks = null, u = 0; u < D.length; u++)
                  Wd(D[u], y);
            } catch (A) {
              Oe(l, l.return, A);
            }
          }
          g && f & 64 && fm(i), un(i, i.return);
          break;
        case 27:
          (n & 2) !== 0 && pm(i);
        case 5:
          i.tag !== 5 && i.tag !== 27 || gm(i), Kt(
            u,
            i,
            n
          ), g && l === null && f & 4 && bc(i), un(i, i.return);
          break;
        case 6:
          gm(i);
          break;
        case 26:
          y = i.stateNode, i.memoizedState !== null || y === null || Pe || hs(
            Nu(y.ownerDocument),
            i.type,
            y
          ), Kt(
            u,
            i,
            n
          ), g && l === null && f & 4 && bc(i), un(i, i.return);
          break;
        case 12:
          Kt(
            u,
            i,
            n
          );
          break;
        case 31:
          Kt(
            u,
            i,
            n
          ), g && f & 4 && Dm(u, i);
          break;
        case 13:
          Kt(
            u,
            i,
            n
          ), g && f & 4 && Om(u, i);
          break;
        case 22:
          i.memoizedState === null && Kt(
            u,
            i,
            n
          ), un(i, i.return);
          break;
        case 30:
          Kt(
            u,
            i,
            n
          ), un(i, i.return);
          break;
        case 7:
          un(i, i.return);
        default:
          Kt(
            u,
            i,
            n
          );
      }
      t = t.sibling;
    }
  }
  function jc(e, t) {
    var n = null;
    e !== null && e.memoizedState !== null && e.memoizedState.cachePool !== null && (n = e.memoizedState.cachePool.pool), e = null, t.memoizedState !== null && t.memoizedState.cachePool !== null && (e = t.memoizedState.cachePool.pool), e !== n && (e != null && e.refCount++, n != null && cu(n));
  }
  function Uc(e, t) {
    e = null, t.alternate !== null && (e = t.alternate.memoizedState.cache), t = t.memoizedState.cache, t !== e && (t.refCount++, e != null && cu(e));
  }
  function Bt(e, t, n, l) {
    var u = (n & 335544064) === n;
    if (t.subtreeFlags & (u ? 10262 : 10256))
      for (t = t.child; t !== null; )
        Am(
          e,
          t,
          n,
          l
        ), t = t.sibling;
    else u && _m(t);
  }
  function Am(e, t, n, l) {
    var u = (n & 335544064) === n;
    u && t.alternate === null && t.return !== null && t.return.alternate !== null && ki(t);
    var i = t.flags;
    switch (t.tag) {
      case 0:
      case 11:
      case 15:
        Bt(
          e,
          t,
          n,
          l
        ), i & 2048 && Cu(9, t);
        break;
      case 1:
        Bt(
          e,
          t,
          n,
          l
        );
        break;
      case 3:
        Bt(
          e,
          t,
          n,
          l
        ), u && Mc && (e = e.containerInfo, e = e.nodeType === 9 ? e.body : e.nodeName === "HTML" ? e.ownerDocument.body : e, e.style.viewTransitionName === "root" && (e.style.viewTransitionName = ""), e = e.ownerDocument.documentElement, e !== null && e.style.viewTransitionName === "none" && (e.style.viewTransitionName = "")), i & 2048 && (i = null, t.alternate !== null && (i = t.alternate.memoizedState.cache), t = t.memoizedState.cache, t !== i && (t.refCount++, i != null && cu(i)));
        break;
      case 12:
        if (i & 2048) {
          Bt(
            e,
            t,
            n,
            l
          ), i = t.stateNode;
          try {
            var f = t.memoizedProps, g = f.id, y = f.onPostCommit;
            typeof y == "function" && y(
              g,
              t.alternate === null ? "mount" : "update",
              i.passiveEffectDuration,
              -0
            );
          } catch (D) {
            Oe(t, t.return, D);
          }
        } else
          Bt(
            e,
            t,
            n,
            l
          );
        break;
      case 31:
        Bt(
          e,
          t,
          n,
          l
        );
        break;
      case 13:
        Bt(
          e,
          t,
          n,
          l
        );
        break;
      case 23:
        break;
      case 22:
        f = t.stateNode, g = t.alternate, t.memoizedState !== null ? (u && g !== null && g.memoizedState === null && ki(g), f._visibility & 2 ? Bt(
          e,
          t,
          n,
          l
        ) : Ru(
          e,
          t
        )) : (u && g !== null && g.memoizedState !== null && ki(t), f._visibility & 2 ? Bt(
          e,
          t,
          n,
          l
        ) : (f._visibility |= 2, _a(
          e,
          t,
          n,
          l,
          (t.subtreeFlags & 10256) !== 0 || !1
        ))), i & 2048 && jc(g, t);
        break;
      case 24:
        Bt(
          e,
          t,
          n,
          l
        ), i & 2048 && Uc(t.alternate, t);
        break;
      case 30:
        u && (i = t.alternate, i !== null && (rn(i.child, !0), rn(t.child, !0))), Bt(
          e,
          t,
          n,
          l
        );
        break;
      default:
        Bt(
          e,
          t,
          n,
          l
        );
    }
  }
  function _a(e, t, n, l, u) {
    for (u = u && ((t.subtreeFlags & 10256) !== 0 || !1), t = t.child; t !== null; ) {
      var i = e, f = t, g = n, y = l, D = f.flags;
      switch (f.tag) {
        case 0:
        case 11:
        case 15:
          _a(
            i,
            f,
            g,
            y,
            u
          ), Cu(8, f);
          break;
        case 23:
          break;
        case 22:
          var A = f.stateNode;
          f.memoizedState !== null ? A._visibility & 2 ? _a(
            i,
            f,
            g,
            y,
            u
          ) : Ru(
            i,
            f
          ) : (A._visibility |= 2, _a(
            i,
            f,
            g,
            y,
            u
          )), u && D & 2048 && jc(
            f.alternate,
            f
          );
          break;
        case 24:
          _a(
            i,
            f,
            g,
            y,
            u
          ), u && D & 2048 && Uc(f.alternate, f);
          break;
        default:
          _a(
            i,
            f,
            g,
            y,
            u
          );
      }
      t = t.sibling;
    }
  }
  function Ru(e, t) {
    if (t.subtreeFlags & 10256)
      for (t = t.child; t !== null; ) {
        var n = e, l = t, u = l.flags;
        switch (l.tag) {
          case 22:
            Ru(n, l), u & 2048 && jc(
              l.alternate,
              l
            );
            break;
          case 24:
            Ru(n, l), u & 2048 && Uc(l.alternate, l);
            break;
          default:
            Ru(n, l);
        }
        t = t.sibling;
      }
  }
  var Bl = 8192;
  function Gl(e, t, n) {
    if (e.subtreeFlags & Bl)
      for (e = e.child; e !== null; )
        Nm(
          e,
          t,
          n
        ), e = e.sibling;
  }
  function Nm(e, t, n) {
    switch (e.tag) {
      case 26:
        Gl(
          e,
          t,
          n
        ), e.flags & Bl && (e.memoizedState !== null ? LS(
          n,
          Zt,
          e.memoizedState,
          e.memoizedProps
        ) : (e = e.stateNode, (t & 335544128) === t && Gp(n, e)));
        break;
      case 5:
        Gl(
          e,
          t,
          n
        ), e.flags & Bl && (e = e.stateNode, (t & 335544128) === t && Gp(n, e));
        break;
      case 3:
      case 4:
        var l = Zt;
        Zt = Nu(e.stateNode.containerInfo), Gl(
          e,
          t,
          n
        ), Zt = l;
        break;
      case 22:
        e.memoizedState === null && (l = e.alternate, l !== null && l.memoizedState !== null ? (l = Bl, Bl = 16777216, Gl(
          e,
          t,
          n
        ), Bl = l) : Gl(
          e,
          t,
          n
        ));
        break;
      case 30:
        if ((e.flags & Bl) !== 0 && (l = e.memoizedProps.name, l != null && l !== "auto")) {
          var u = e.stateNode;
          u.paired = null, Tt === null && (Tt = /* @__PURE__ */ new Map()), Tt.set(l, u);
        }
        Gl(
          e,
          t,
          n
        );
        break;
      default:
        Gl(
          e,
          t,
          n
        );
    }
  }
  function jm(e) {
    var t = e.alternate;
    if (t !== null && (e = t.child, e !== null)) {
      t.child = null;
      do
        t = e.sibling, e.sibling = null, e = t;
      while (e !== null);
    }
  }
  function Tu(e) {
    var t = e.deletions;
    if ((e.flags & 16) !== 0) {
      if (t !== null)
        for (var n = 0; n < t.length; n++) {
          var l = t[n];
          ke = l, Hm(
            l,
            e
          );
        }
      jm(e);
    }
    if (e.subtreeFlags & 10256)
      for (e = e.child; e !== null; )
        Um(e), e = e.sibling;
  }
  function Um(e) {
    switch (e.tag) {
      case 0:
      case 11:
      case 15:
        Tu(e), e.flags & 2048 && ll(9, e, e.return);
        break;
      case 3:
        Tu(e);
        break;
      case 12:
        Tu(e);
        break;
      case 22:
        var t = e.stateNode;
        e.memoizedState !== null && t._visibility & 2 && (e.return === null || e.return.tag !== 13) ? (t._visibility &= -3, no(e)) : Tu(e);
        break;
      default:
        Tu(e);
    }
  }
  function no(e) {
    var t = e.deletions;
    if ((e.flags & 16) !== 0) {
      if (t !== null)
        for (var n = 0; n < t.length; n++) {
          var l = t[n];
          ke = l, Hm(
            l,
            e
          );
        }
      jm(e);
    }
    for (e = e.child; e !== null; ) {
      switch (t = e, t.tag) {
        case 0:
        case 11:
        case 15:
          ll(8, t, t.return), no(t);
          break;
        case 22:
          n = t.stateNode, n._visibility & 2 && (n._visibility &= -3, no(t));
          break;
        default:
          no(t);
      }
      e = e.sibling;
    }
  }
  function Hm(e, t) {
    for (; ke !== null; ) {
      var n = ke;
      switch (n.tag) {
        case 0:
        case 11:
        case 15:
          ll(8, n, t);
          break;
        case 23:
        case 22:
          if (n.memoizedState !== null && n.memoizedState.cachePool !== null) {
            var l = n.memoizedState.cachePool.pool;
            l != null && l.refCount++;
          }
          break;
        case 24:
          cu(n.memoizedState.cache);
      }
      if (l = n.child, l !== null) l.return = n, ke = l;
      else
        e: for (n = e; ke !== null; ) {
          l = ke;
          var u = l.sibling, i = l.return;
          if (Rm(l), l === n) {
            ke = null;
            break e;
          }
          if (u !== null) {
            u.return = i, ke = u;
            break e;
          }
          ke = i;
        }
    }
  }
  var Ny = {
    getCacheForType: function(e) {
      var t = tt(Ye), n = t.data.get(e);
      return n === void 0 && (n = e(), t.data.set(e, n)), n;
    },
    cacheSignal: function() {
      return tt(Ye).controller.signal;
    }
  }, jy = typeof WeakMap == "function" ? WeakMap : Map, xe = 0, Ae = null, me = null, ve = 0, De = 0, Dt = null, ul = !1, ba = !1, Hc = !1, jn = 0, Be = 0, il = 0, ql = 0, lo = 0, Ot = 0, Ca = 0, Du = null, ht = null, Vc = !1, ao = 0, Vm = 0, uo = 1 / 0, io = null, ol = null, Ve = 0, $t = null, Yl = null, dn = 0, Lc = 0, Bc = null, Lm = null, Ea = null, xa = null, Ra = null, Ou = 0, oo = null;
  function wt() {
    return (xe & 2) !== 0 && ve !== 0 ? ve & -ve : J.T !== null ? Ic() : qf();
  }
  function Bm() {
    if (Ot === 0)
      if ((ve & 536870912) === 0 || ge) {
        var e = ti;
        ti <<= 1, (ti & 3932160) === 0 && (ti = 262144), Ot = e;
      } else Ot = 536870912;
    return e = nt.current, e !== null && (e.flags |= 32), Ot;
  }
  function Ta(e, t) {
    if (t != null) {
      var n = e.stateNode, l = n.ref;
      l === null && (l = n.ref = Sp(
        xn(e.memoizedProps, n)
      )), xa === null && (xa = []), xa.push(t.bind(null, l));
    }
  }
  function yt(e, t, n) {
    (e === Ae && (De === 2 || De === 9) || e.cancelPendingCommit !== null) && (Da(e, 0), rl(
      e,
      ve,
      Ot,
      !1
    )), Ia(e, n), ((xe & 2) === 0 || e !== Ae) && (e === Ae && ((xe & 2) === 0 && (ql |= n), Be === 4 && rl(
      e,
      ve,
      Ot,
      !1
    )), gn(e));
  }
  function Gm(e, t, n) {
    if ((xe & 6) !== 0) throw Error(c(327));
    var l = !n && (t & 127) === 0 && (t & e.expiredLanes) === 0 || $a(e, t), u = l ? Vy(e, t) : qc(e, t, !0), i = l;
    do {
      if (u === 0) {
        ba && !l && rl(e, t, 0, !1);
        break;
      } else {
        if (n = e.current.alternate, i && !Uy(n)) {
          u = qc(e, t, !1), i = !1;
          continue;
        }
        if (u === 2) {
          if (i = t, e.errorRecoveryDisabledLanes & i)
            var f = 0;
          else
            f = e.pendingLanes & -536870913, f = f !== 0 ? f : f & 536870912 ? 536870912 : 0;
          if (f !== 0) {
            t = f;
            e: {
              var g = e;
              u = Du;
              var y = g.current.memoizedState.isDehydrated;
              if (y && (Da(g, f).flags |= 256), f = qc(
                g,
                f,
                !1
              ), f !== 2 && f !== 6) {
                if (Hc && !y) {
                  g.errorRecoveryDisabledLanes |= i, ql |= i, u = 4;
                  break e;
                }
                i = ht, ht = u, i !== null && (ht === null ? ht = i : ht.push.apply(
                  ht,
                  i
                ));
              }
              u = f;
            }
            if (i = !1, u !== 2) continue;
          }
        }
        if (u === 1) {
          Da(e, 0), rl(e, t, 0, !0);
          break;
        }
        e: {
          switch (l = e, i = u, i) {
            case 0:
            case 1:
              throw Error(c(345));
            case 4:
              if ((t & 4194048) !== t && (t & 62914560) !== t)
                break;
            case 6:
              rl(
                l,
                t,
                Ot,
                !ul
              );
              break e;
            case 2:
              ht = null;
              break;
            case 3:
            case 5:
              break;
            default:
              throw Error(c(329));
          }
          if ((t & 62914560) === t && (u = ao + 300 - _t(), 10 < u)) {
            if (rl(
              l,
              t,
              Ot,
              !ul
            ), li(l, 0, !0) !== 0) break e;
            dn = t, l.timeoutHandle = is(
              qm.bind(
                null,
                l,
                n,
                ht,
                io,
                Vc,
                t,
                Ot,
                ql,
                Ca,
                ul,
                i,
                "Throttled",
                -0,
                0
              ),
              u
            );
            break e;
          }
          qm(
            l,
            n,
            ht,
            io,
            Vc,
            t,
            Ot,
            ql,
            Ca,
            ul,
            i,
            null,
            -0,
            0
          );
        }
      }
      break;
    } while (!0);
    gn(e);
  }
  function qm(e, t, n, l, u, i, f, g, y, D, A, H, R, M) {
    e.timeoutHandle = -1;
    var Y = t.subtreeFlags, I = (i & 335544064) === i;
    if (H = null, (I || Y & 8192 || (Y & 16785408) === 16785408) && (H = {
      stylesheets: null,
      count: 0,
      imgCount: 0,
      imgBytes: 0,
      suspenseyImages: [],
      waitingForImages: !0,
      waitingForViewTransition: !1,
      unsuspend: nn
    }, Tt = null, Nm(
      t,
      i,
      H
    ), I && (Y = H, I = e.containerInfo, I = (I.nodeType === 9 ? I : I.ownerDocument).__reactViewTransition, I != null && (Y.count++, Y.waitingForViewTransition = !0, Y = Hu.bind(Y), I.finished.then(Y, Y))), Y = (i & 62914560) === i ? ao - _t() : (i & 4194048) === i ? Vm - _t() : 0, Y = BS(
      H,
      Y
    ), Y !== null)) {
      dn = i, e.cancelPendingCommit = Y(
        Im.bind(
          null,
          e,
          t,
          i,
          n,
          l,
          u,
          f,
          g,
          y,
          D,
          A,
          H,
          null,
          R,
          M
        )
      ), rl(e, i, f, !D);
      return;
    }
    Im(
      e,
      t,
      i,
      n,
      l,
      u,
      f,
      g,
      y,
      D,
      A,
      H
    );
  }
  function Uy(e) {
    for (var t = e; ; ) {
      var n = t.tag;
      if ((n === 0 || n === 11 || n === 15) && t.flags & 16384 && (n = t.updateQueue, n !== null && (n = n.stores, n !== null)))
        for (var l = 0; l < n.length; l++) {
          var u = n[l], i = u.getSnapshot;
          u = u.value;
          try {
            if (!xt(i(), u)) return !1;
          } catch {
            return !1;
          }
        }
      if (n = t.child, t.subtreeFlags & 16384 && n !== null)
        n.return = t, t = n;
      else {
        if (t === e) break;
        for (; t.sibling === null; ) {
          if (t.return === null || t.return === e) return !0;
          t = t.return;
        }
        t.sibling.return = t.return, t = t.sibling;
      }
    }
    return !0;
  }
  function rl(e, t, n, l) {
    t = Hf(e, t), t &= ~lo, t &= ~ql, e.suspendedLanes |= t, e.pingedLanes &= ~t, l && (e.warmLanes |= t), l = e.expirationTimes;
    for (var u = t; 0 < u; ) {
      var i = 31 - Ct(u), f = 1 << i;
      l[i] = -1, u &= ~f;
    }
    n !== 0 && Lf(e, n, t);
  }
  function ro() {
    return (xe & 6) === 0 ? (wu(0), !1) : !0;
  }
  function Gc() {
    if (me !== null) {
      if (De === 0)
        var e = me.return;
      else
        e = me, On = wl = null, $r(e), ga = null, du = 0, e = me;
      for (; e !== null; )
        sm(e.alternate, e), e = e.return;
      me = null;
    }
  }
  function Da(e, t) {
    var n = e.timeoutHandle;
    return n !== -1 && (e.timeoutHandle = -1, uS(n)), n = e.cancelPendingCommit, n !== null && (e.cancelPendingCommit = null, n()), dn = 0, Gc(), Ae = e, me = n = Tn(e.current, null), ve = t, De = 0, Dt = null, ul = !1, ba = $a(e, t), Hc = !1, Ca = Ot = lo = ql = il = Be = 0, ht = Du = null, Vc = !1, jn = Hf(e, t), vi(), n;
  }
  function Ym(e, t) {
    fe = null, J.H = qi, t === da || t === Di ? (t = Id(), De = 3) : t === Ur ? (t = Id(), De = 4) : De = t === cc ? 8 : t !== null && typeof t == "object" && typeof t.then == "function" ? 6 : 1, Dt = t, me === null && (Be = 1, Yi(
      e,
      Ut(t, e.current)
    ));
  }
  function Xm() {
    var e = nt.current;
    return e === null ? !0 : (ve & 4194048) === ve ? ot === null : (ve & 62914560) === ve || (ve & 536870912) !== 0 ? e === ot : !1;
  }
  function Qm() {
    var e = J.H;
    return J.H = qi, e === null ? qi : e;
  }
  function Fm() {
    var e = J.A;
    return J.A = Ny, e;
  }
  function co() {
    Be = 4, ul || (ve & 4194048) !== ve && nt.current !== null || (ba = !0), (il & 134217727) === 0 && (ql & 134217727) === 0 || Ae === null || rl(
      Ae,
      ve,
      Ot,
      !1
    );
  }
  function qc(e, t, n) {
    var l = xe;
    xe |= 2;
    var u = Qm(), i = Fm();
    (Ae !== e || ve !== t) && (io = null, Da(e, t)), t = !1;
    var f = Be;
    e: do
      try {
        if (De !== 0 && me !== null) {
          var g = me, y = Dt;
          switch (De) {
            case 8:
              Gc(), f = 6;
              break e;
            case 3:
            case 2:
            case 9:
            case 6:
              nt.current === null && (t = !0);
              var D = De;
              if (De = 0, Dt = null, Oa(e, g, y, D), n && ba) {
                f = 0;
                break e;
              }
              break;
            default:
              D = De, De = 0, Dt = null, Oa(e, g, y, D);
          }
        }
        Hy(), f = Be;
        break;
      } catch (A) {
        Ym(e, A);
      }
    while (!0);
    return t && e.shellSuspendCounter++, On = wl = null, xe = l, J.H = u, J.A = i, me === null && (Ae = null, ve = 0, vi()), f;
  }
  function Hy() {
    for (; me !== null; ) Zm(me);
  }
  function Vy(e, t) {
    var n = xe;
    xe |= 2;
    var l = Qm(), u = Fm();
    Ae !== e || ve !== t ? (io = null, uo = _t() + 500, Da(e, t)) : ba = $a(
      e,
      t
    );
    e: do
      try {
        if (De !== 0 && me !== null) {
          t = me;
          var i = Dt;
          t: switch (De) {
            case 1:
              De = 0, Dt = null, Oa(e, t, i, 1);
              break;
            case 2:
            case 9:
              if (Kd(i)) {
                De = 0, Dt = null, Km(t);
                break;
              }
              t = function() {
                De !== 2 && De !== 9 || Ae !== e || (De = 7), gn(e);
              }, i.then(t, t);
              break e;
            case 3:
              De = 7;
              break e;
            case 4:
              De = 5;
              break e;
            case 7:
              Kd(i) ? (De = 0, Dt = null, Km(t)) : (De = 0, Dt = null, Oa(e, t, i, 7));
              break;
            case 5:
              var f = null;
              switch (me.tag) {
                case 26:
                  f = me.memoizedState;
                case 5:
                case 27:
                  var g = me;
                  if (f ? Lp(f) : g.stateNode.complete) {
                    De = 0, Dt = null;
                    var y = g.sibling;
                    if (y !== null) me = y;
                    else {
                      var D = g.return;
                      D !== null ? (me = D, so(D)) : me = null;
                    }
                    break t;
                  }
              }
              De = 0, Dt = null, Oa(e, t, i, 5);
              break;
            case 6:
              De = 0, Dt = null, Oa(e, t, i, 6);
              break;
            case 8:
              Gc(), Be = 6;
              break e;
            default:
              throw Error(c(462));
          }
        }
        Ly();
        break;
      } catch (A) {
        Ym(e, A);
      }
    while (!0);
    return On = wl = null, J.H = l, J.A = u, xe = n, me !== null ? 0 : (Ae = null, ve = 0, vi(), Be);
  }
  function Ly() {
    for (; me !== null && !t0(); )
      Zm(me);
  }
  function Zm(e) {
    var t = rm(e.alternate, e, jn);
    e.memoizedProps = e.pendingProps, t === null ? so(e) : me = t;
  }
  function Km(e) {
    var t = e, n = t.alternate;
    switch (t.tag) {
      case 15:
      case 0:
        t = tm(
          n,
          t,
          t.pendingProps,
          t.type,
          void 0,
          ve
        );
        break;
      case 11:
        t = tm(
          n,
          t,
          t.pendingProps,
          t.type.render,
          t.ref,
          ve
        );
        break;
      case 5:
        $r(t);
        var l = t;
        l === Je && (ge ? (Ci(l), l.tag === 5 && l.stateNode != null && (je = l.stateNode)) : (Ci(l), ge = !0));
      default:
        sm(n, t), t = me = Hd(t, jn), t = rm(n, t, jn);
    }
    e.memoizedProps = e.pendingProps, t === null ? so(e) : me = t;
  }
  function Oa(e, t, n, l) {
    On = wl = null, $r(t), ga = null, du = 0;
    var u = t.return;
    try {
      if (Ry(
        e,
        u,
        t,
        n,
        ve
      )) {
        Be = 1, Yi(
          e,
          Ut(n, e.current)
        ), me = null;
        return;
      }
    } catch (i) {
      if (u !== null) throw me = u, i;
      Be = 1, Yi(
        e,
        Ut(n, e.current)
      ), me = null;
      return;
    }
    t.flags & 32768 ? (ge || l === 1 ? e = !0 : ba || (ve & 536870912) !== 0 ? e = !1 : (ul = e = !0, (l === 2 || l === 9 || l === 3 || l === 6) && (l = nt.current, l !== null && l.tag === 13 && (l.flags |= 16384))), $m(t, e)) : so(t);
  }
  function so(e) {
    var t = e;
    do {
      if ((t.flags & 32768) !== 0) {
        $m(
          t,
          ul
        );
        return;
      }
      e = t.return;
      var n = wy(
        t.alternate,
        t,
        jn
      );
      if (n !== null) {
        me = n;
        return;
      }
      if (t = t.sibling, t !== null) {
        me = t;
        return;
      }
      me = t = e;
    } while (t !== null);
    Be === 0 && (Be = 5);
  }
  function $m(e, t) {
    do {
      var n = zy(e.alternate, e);
      if (n !== null) {
        n.flags &= 32767, me = n;
        return;
      }
      if (n = e.return, n !== null && (n.flags |= 32768, n.subtreeFlags = 0, n.deletions = null), !t && (e = e.sibling, e !== null)) {
        me = e;
        return;
      }
      me = e = n;
    } while (e !== null);
    Be = 6, me = null;
  }
  function Im(e, t, n, l, u, i, f, g, y, D, A, H) {
    e.cancelPendingCommit = null;
    do
      fo();
    while (Ve !== 0);
    if ((xe & 6) !== 0) throw Error(c(327));
    if (t !== null) {
      if (t === e.current) throw Error(c(177));
      e === Ae && (me = Ae = null, ve = 0), Yl = t, $t = e, dn = n, Bc = u, Lm = l, By(
        e,
        t,
        n,
        f,
        g,
        y,
        H
      );
    }
  }
  function By(e, t, n, l, u, i, f) {
    var g = t.lanes | t.childLanes;
    if (Lc = g, g |= Cr, f0(
      e,
      n,
      g,
      l,
      u,
      i
    ), xa = null, (n & 335544064) === n ? (Ra = gy(e), l = 10262) : (Ra = null, l = 10256), (t.subtreeFlags & l) !== 0 || (t.flags & l) !== 0 ? (e.callbackNode = null, e.callbackPriority = 0, Fy(Wu, function() {
      return Fc(), null;
    })) : (e.callbackNode = null, e.callbackPriority = 0), Ji = !1, l = (t.flags & 13878) !== 0, (t.subtreeFlags & 13878) !== 0 || l) {
      l = J.T, J.T = null, u = oe.p, oe.p = 2, i = xe, xe |= 4;
      try {
        My(e, t, n);
      } finally {
        xe = i, oe.p = u, J.T = l;
      }
    }
    Ve = 1, Ji ? Ea = fS(
      f,
      e.containerInfo,
      Ra,
      Yc,
      Xc,
      qy,
      Qc,
      Fc,
      Gy
    ) : (Yc(), Xc(), Qc());
  }
  function Gy(e) {
    if (Ve !== 0) {
      var t = $t.onRecoverableError;
      t(e, { componentStack: null });
    }
  }
  function qy() {
    Ve === 3 && (Ve = 0, Mm(Yl, $t), Ve = 4);
  }
  function Yc() {
    if (Ve === 1) {
      Ve = 0;
      var e = $t, t = Yl, n = dn, l = (t.flags & 13878) !== 0;
      if ((t.subtreeFlags & 13878) !== 0 || l) {
        l = J.T, J.T = null;
        var u = oe.p;
        oe.p = 2;
        var i = xe;
        xe |= 4;
        try {
          xu = Wi = !1, wm(t, e, n), n = ls;
          var f = Td(e.containerInfo), g = n.focusedElem, y = n.selectionRange;
          if (f !== g && g && g.ownerDocument && Rd(
            g.ownerDocument.documentElement,
            g
          )) {
            if (y !== null && hr(g)) {
              var D = y.start, A = y.end;
              if (A === void 0 && (A = D), "selectionStart" in g)
                g.selectionStart = D, g.selectionEnd = Math.min(
                  A,
                  g.value.length
                );
              else {
                var H = g.ownerDocument || document, R = H && H.defaultView || window;
                if (R.getSelection) {
                  var M = R.getSelection(), Y = g.textContent.length, I = Math.min(y.start, Y), de = y.end === void 0 ? I : Math.min(y.end, Y);
                  !M.extend && I > de && (f = de, de = I, I = f);
                  var T = xd(
                    g,
                    I
                  ), C = xd(
                    g,
                    de
                  );
                  if (T && C && (M.rangeCount !== 1 || M.anchorNode !== T.node || M.anchorOffset !== T.offset || M.focusNode !== C.node || M.focusOffset !== C.offset)) {
                    var z = H.createRange();
                    z.setStart(T.node, T.offset), M.removeAllRanges(), I > de ? (M.addRange(z), M.extend(C.node, C.offset)) : (z.setEnd(C.node, C.offset), M.addRange(z));
                  }
                }
              }
            }
            for (H = [], M = g; M = M.parentNode; )
              M.nodeType === 1 && H.push({
                element: M,
                left: M.scrollLeft,
                top: M.scrollTop
              });
            for (typeof g.focus == "function" && g.focus(), g = 0; g < H.length; g++) {
              var U = H[g];
              U.element.scrollLeft = U.left, U.element.scrollTop = U.top;
            }
          }
          Ha = !!ns, ls = ns = null;
        } finally {
          xe = i, oe.p = u, J.T = l;
        }
      }
      e.current = t, Ve = 2;
    }
  }
  function Xc() {
    if (Ve === 2) {
      Ve = 0;
      var e = $t, t = Yl, n = (t.flags & 8772) !== 0;
      if ((t.subtreeFlags & 8772) !== 0 || n) {
        n = J.T, J.T = null;
        var l = oe.p;
        oe.p = 2;
        var u = xe;
        xe |= 4;
        try {
          Em(e, t.alternate, t);
        } finally {
          xe = u, oe.p = l, J.T = n;
        }
      }
      Ve = 3;
    }
  }
  function Qc() {
    if (Ve === 4 || Ve === 3) {
      Ve = 0;
      var e = Ea;
      Ea = null, n0();
      var t = $t, n = Yl, l = dn, u = Lm, i = (l & 335544064) === l ? 10262 : 10256;
      if ((n.subtreeFlags & i) !== 0 || (n.flags & i) !== 0 ? Ve = 5 : (Ve = 0, Yl = $t = null, Jm(t, t.pendingLanes)), i = t.pendingLanes, i === 0 && (ol = null), Wo(l), n = n.stateNode, bt && typeof bt.onCommitFiberRoot == "function")
        try {
          bt.onCommitFiberRoot(
            Ka,
            n,
            void 0,
            (n.current.flags & 128) === 128
          );
        } catch {
        }
      if (u !== null) {
        n = J.T, i = oe.p, oe.p = 2, J.T = null;
        try {
          for (var f = t.onRecoverableError, g = 0; g < u.length; g++) {
            var y = u[g];
            f(y.value, {
              componentStack: y.stack
            });
          }
        } finally {
          J.T = n, oe.p = i;
        }
      }
      if (u = xa, f = Ra, Ra = null, u !== null && (xa = null, f === null && (f = []), e !== null))
        for (y = 0; y < u.length; y++)
          n = (0, u[y])(
            f
          ), n !== void 0 && e.finished.finally(n);
      (dn & 3) !== 0 && fo(), gn(t), i = t.pendingLanes, (l & 261930) !== 0 && (i & 42) !== 0 ? t === oo ? Ou++ : (Ou = 0, oo = t) : (Ou = 0, oo = null), wu(0);
    }
  }
  function Jm(e, t) {
    (e.pooledCacheLanes &= t) === 0 && (t = e.pooledCache, t != null && (e.pooledCache = null, cu(t)));
  }
  function fo() {
    return Ea !== null && (Ea.skipTransition(), Ea = null), Yc(), Xc(), Qc(), Fc();
  }
  function Fc() {
    if (Ve !== 5) return !1;
    var e = $t, t = Lc;
    Lc = 0;
    var n = Wo(dn), l = J.T, u = oe.p;
    try {
      oe.p = 32 > n ? 32 : n, J.T = null, n = Bc, Bc = null;
      var i = $t, f = dn;
      if (Ve = 0, Yl = $t = null, dn = 0, (xe & 6) !== 0) throw Error(c(331));
      var g = xe;
      if (xe |= 4, Um(i.current), Am(
        i,
        i.current,
        f,
        n
      ), xe = g, wu(0, !1), bt && typeof bt.onPostCommitFiberRoot == "function")
        try {
          bt.onPostCommitFiberRoot(Ka, i);
        } catch {
        }
      return !0;
    } finally {
      oe.p = u, J.T = l, Jm(e, t);
    }
  }
  function Pm(e, t, n) {
    t = Ut(n, t), t = rc(e.stateNode, t, 2), e = Wn(e, t, 2), e !== null && (Ia(e, 2), gn(e));
  }
  function Oe(e, t, n) {
    if (e.tag === 3)
      Pm(e, e, n);
    else
      for (; t !== null; ) {
        if (t.tag === 3) {
          Pm(
            t,
            e,
            n
          );
          break;
        } else if (t.tag === 1) {
          var l = t.stateNode;
          if (typeof t.type.getDerivedStateFromError == "function" || typeof l.componentDidCatch == "function" && (ol === null || !ol.has(l))) {
            e = Ut(n, e), n = Kg(2), l = Wn(t, n, 2), l !== null && ($g(
              n,
              l,
              t,
              e
            ), Ia(l, 2), gn(l));
            break;
          }
        }
        t = t.return;
      }
  }
  function Zc(e, t, n) {
    var l = e.pingCache;
    if (l === null) {
      l = e.pingCache = new jy();
      var u = /* @__PURE__ */ new Set();
      l.set(t, u);
    } else
      u = l.get(t), u === void 0 && (u = /* @__PURE__ */ new Set(), l.set(t, u));
    u.has(n) || (Hc = !0, u.add(n), e = Yy.bind(null, e, t, n), t.then(e, e));
  }
  function Yy(e, t, n) {
    var l = e.pingCache;
    l !== null && l.delete(t), e.pingedLanes |= e.suspendedLanes & n, e.warmLanes &= ~n, Ae === e && (ve & n) === n && ((Be === 4 || Be === 3 && (ve & 62914560) === ve && 300 > _t() - ao) && (xe & 2) === 0 ? Da(e, 0) : lo |= n, Ca === ve && (Ca = 0)), gn(e);
  }
  function km(e, t) {
    t === 0 && (t = Vf()), e = Tl(e, t), e !== null && (Ia(e, t), gn(e));
  }
  function Xy(e) {
    var t = e.memoizedState, n = 0;
    t !== null && (n = t.retryLane), km(e, n);
  }
  function Qy(e, t) {
    var n = 0;
    switch (e.tag) {
      case 31:
      case 13:
        var l = e.stateNode, u = e.memoizedState;
        u !== null && (n = u.retryLane);
        break;
      case 19:
        l = e.stateNode;
        break;
      case 22:
        l = e.stateNode._retryCache;
        break;
      default:
        throw Error(c(314));
    }
    l !== null && l.delete(t), km(e, n);
  }
  function Fy(e, t) {
    return Io(e, t);
  }
  var wa = null, za = null, Kc = !1, go = !1, $c = !1, cl = 0;
  function gn(e) {
    e !== za && e.next === null && (za === null ? wa = za = e : za = za.next = e), go = !0, Kc || (Kc = !0, Ky());
  }
  function wu(e, t) {
    if (!$c && go) {
      $c = !0;
      do
        for (var n = !1, l = wa; l !== null; ) {
          if (e !== 0) {
            var u = l.pendingLanes;
            if (u === 0) var i = 0;
            else {
              var f = l.suspendedLanes, g = l.pingedLanes;
              i = (1 << 31 - Ct(42 | e) + 1) - 1, i &= u & ~(f & ~g), i = i & 201326741 ? i & 201326741 | 1 : i ? i | 2 : 0;
            }
            i !== 0 && (n = !0, np(l, i));
          } else
            i = ve, i = li(
              l,
              l === Ae ? i : 0,
              l.cancelPendingCommit !== null || l.timeoutHandle !== -1
            ), (i & 3) === 0 || $a(l, i) || (n = !0, np(l, i));
          l = l.next;
        }
      while (n);
      $c = !1;
    }
  }
  function Zy() {
    Wm();
  }
  function Wm() {
    go = Kc = !1;
    var e = 0;
    cl !== 0 && aS() && (e = cl);
    for (var t = _t(), n = null, l = wa; l !== null; ) {
      var u = l.next, i = ep(l, t);
      i === 0 ? (l.next = null, n === null ? wa = u : n.next = u, u === null && (za = n)) : (n = l, (e !== 0 || (i & 3) !== 0) && (go = !0)), l = u;
    }
    Ve !== 0 && Ve !== 5 || wu(e), cl !== 0 && (cl = 0);
  }
  function ep(e, t) {
    for (var n = e.suspendedLanes, l = e.pingedLanes, u = e.expirationTimes, i = e.pendingLanes & -62914561; 0 < i; ) {
      var f = 31 - Ct(i), g = 1 << f, y = u[f];
      y === -1 ? ((g & n) === 0 || (g & l) !== 0) && (u[f] = s0(g, t)) : y <= t && (e.expiredLanes |= g), i &= ~g;
    }
    if (t = Ae, n = ve, n = li(
      e,
      e === t ? n : 0,
      e.cancelPendingCommit !== null || e.timeoutHandle !== -1
    ), l = e.callbackNode, n === 0 || e === t && (De === 2 || De === 9) || e.cancelPendingCommit !== null)
      return l !== null && l !== null && Jo(l), e.callbackNode = null, e.callbackPriority = 0;
    if ((n & 3) === 0 || $a(e, n)) {
      if (t = n & -n, t === e.callbackPriority) return t;
      switch (l !== null && Jo(l), Wo(n)) {
        case 2:
        case 8:
          n = jf;
          break;
        case 32:
          n = Wu;
          break;
        case 268435456:
          n = Uf;
          break;
        default:
          n = Wu;
      }
      return l = tp.bind(null, e), n = Io(n, l), e.callbackPriority = t, e.callbackNode = n, t;
    }
    return l !== null && l !== null && Jo(l), e.callbackPriority = 2, e.callbackNode = null, 2;
  }
  function tp(e, t) {
    if (Ve !== 0 && Ve !== 5)
      return e.callbackNode = null, e.callbackPriority = 0, null;
    var n = e.callbackNode;
    if (fo() && e.callbackNode !== n)
      return null;
    var l = ve;
    return l = li(
      e,
      e === Ae ? l : 0,
      e.cancelPendingCommit !== null || e.timeoutHandle !== -1
    ), l === 0 ? null : (Gm(e, l, t), ep(e, _t()), e.callbackNode != null && e.callbackNode === n ? tp.bind(null, e) : null);
  }
  function np(e, t) {
    if (fo()) return null;
    Gm(e, t, !0);
  }
  function Ky() {
    iS(function() {
      (xe & 6) !== 0 ? Io(
        Nf,
        Zy
      ) : Wm();
    });
  }
  function Ic() {
    if (cl === 0) {
      var e = Al;
      e === 0 && (e = ei, ei <<= 1, (ei & 261888) === 0 && (ei = 256)), cl = e;
    }
    return cl;
  }
  function lp(e) {
    return e == null || typeof e == "symbol" || typeof e == "boolean" ? null : typeof e == "function" ? e : ri(e);
  }
  function $y(e, t, n, l, u) {
    if (t === "submit" && n && n.stateNode === u) {
      var i = lp(
        (u[gt] || null).action
      ), f = l.submitter;
      f && (t = (t = f[gt] || null) ? lp(t.formAction) : f.getAttribute("formAction"), t !== null && (i = t, f = null));
      var g = new di(
        "action",
        "action",
        null,
        l,
        u
      );
      e.push({
        event: g,
        listeners: [
          {
            instance: null,
            listener: function() {
              if (l.defaultPrevented) {
                if (cl !== 0) {
                  var y = new FormData(u, f);
                  lc(
                    n,
                    {
                      pending: !0,
                      data: y,
                      method: u.method,
                      action: i
                    },
                    null,
                    y
                  );
                }
              } else
                typeof i == "function" && (g.preventDefault(), y = new FormData(u, f), lc(
                  n,
                  {
                    pending: !0,
                    data: y,
                    method: u.method,
                    action: i
                  },
                  i,
                  y
                ));
            },
            currentTarget: u
          }
        ]
      });
    }
  }
  for (var Jc = 0; Jc < br.length; Jc++) {
    var Pc = br[Jc], Iy = Pc.toLowerCase(), Jy = Pc[0].toUpperCase() + Pc.slice(1);
    Qt(
      Iy,
      "on" + Jy
    );
  }
  Qt(wd, "onAnimationEnd"), Qt(zd, "onAnimationIteration"), Qt(Md, "onAnimationStart"), Qt("dblclick", "onDoubleClick"), Qt("focusin", "onFocus"), Qt("focusout", "onBlur"), Qt(uy, "onTransitionRun"), Qt(iy, "onTransitionStart"), Qt(oy, "onTransitionCancel"), Qt(Ad, "onTransitionEnd"), kl("onMouseEnter", ["mouseout", "mouseover"]), kl("onMouseLeave", ["mouseout", "mouseover"]), kl("onPointerEnter", ["pointerout", "pointerover"]), kl("onPointerLeave", ["pointerout", "pointerover"]), El(
    "onChange",
    "change click focusin focusout input keydown keyup selectionchange".split(" ")
  ), El(
    "onSelect",
    "focusout contextmenu dragend focusin keydown keyup mousedown mouseup selectionchange".split(
      " "
    )
  ), El("onBeforeInput", [
    "compositionend",
    "keypress",
    "textInput",
    "paste"
  ]), El(
    "onCompositionEnd",
    "compositionend focusout keydown keypress keyup mousedown".split(" ")
  ), El(
    "onCompositionStart",
    "compositionstart focusout keydown keypress keyup mousedown".split(" ")
  ), El(
    "onCompositionUpdate",
    "compositionupdate focusout keydown keypress keyup mousedown".split(" ")
  );
  var zu = "abort canplay canplaythrough durationchange emptied encrypted ended error loadeddata loadedmetadata loadstart pause play playing progress ratechange resize seeked seeking stalled suspend timeupdate volumechange waiting".split(
    " "
  ), Py = new Set(
    "beforetoggle cancel close invalid load scroll scrollend toggle".split(" ").concat(zu)
  );
  function ap(e, t) {
    t = (t & 4) !== 0;
    for (var n = 0; n < e.length; n++) {
      var l = e[n], u = l.event;
      l = l.listeners;
      e: {
        var i = void 0;
        if (t)
          for (var f = l.length - 1; 0 <= f; f--) {
            var g = l[f], y = g.instance, D = g.currentTarget;
            if (g = g.listener, y !== i && u.isPropagationStopped())
              break e;
            i = g, u.currentTarget = D;
            try {
              i(u);
            } catch (A) {
              pi(A);
            }
            u.currentTarget = null, i = y;
          }
        else
          for (f = 0; f < l.length; f++) {
            if (g = l[f], y = g.instance, D = g.currentTarget, g = g.listener, y !== i && u.isPropagationStopped())
              break e;
            i = g, u.currentTarget = D;
            try {
              i(u);
            } catch (A) {
              pi(A);
            }
            u.currentTarget = null, i = y;
          }
      }
    }
  }
  function pe(e, t) {
    var n = t[Xf];
    n === void 0 && (n = t[Xf] = /* @__PURE__ */ new Set());
    var l = e + "__bubble";
    n.has(l) || (up(t, e, 2, !1), n.add(l));
  }
  function kc(e, t, n) {
    var l = 0;
    t && (l |= 4), up(
      n,
      e,
      l,
      t
    );
  }
  var mo = "_reactListening" + Math.random().toString(36).slice(2);
  function Wc(e) {
    if (!e[mo]) {
      e[mo] = !0, Zf.forEach(function(n) {
        n !== "selectionchange" && (Py.has(n) || kc(n, !1, e), kc(n, !0, e));
      });
      var t = e.nodeType === 9 ? e : e.ownerDocument;
      t === null || t[mo] || (t[mo] = !0, kc("selectionchange", !1, t));
    }
  }
  function up(e, t, n, l) {
    switch ($p(t)) {
      case 2:
        var u = XS;
        break;
      case 8:
        u = QS;
        break;
      default:
        u = Ss;
    }
    n = u.bind(
      null,
      t,
      n,
      e
    ), u = void 0, !or || t !== "touchstart" && t !== "touchmove" && t !== "wheel" || (u = !0), l ? u !== void 0 ? e.addEventListener(t, n, {
      capture: !0,
      passive: u
    }) : e.addEventListener(t, n, !0) : u !== void 0 ? e.addEventListener(t, n, {
      passive: u
    }) : e.addEventListener(t, n, !1);
  }
  function es(e, t, n, l, u) {
    var i = l;
    if ((t & 1) === 0 && (t & 2) === 0 && l !== null)
      e: for (; ; ) {
        if (l === null) return;
        var f = l.tag;
        if (f === 3 || f === 4) {
          var g = l.stateNode.containerInfo;
          if (g === u) break;
          if (f === 4)
            for (f = l.return; f !== null; ) {
              var y = f.tag;
              if ((y === 3 || y === 4) && f.stateNode.containerInfo === u)
                return;
              f = f.return;
            }
          for (; g !== null; ) {
            if (f = Cl(g), f === null) return;
            if (y = f.tag, y === 5 || y === 6 || y === 26 || y === 27) {
              l = i = f;
              continue e;
            }
            g = g.parentNode;
          }
        }
        l = l.return;
      }
    ud(function() {
      var D = i, A = ur(n), H = [];
      e: {
        var R = Nd.get(e);
        if (R !== void 0) {
          var M = di, Y = e;
          switch (e) {
            case "keypress":
              if (si(n) === 0) break e;
            case "keydown":
            case "keyup":
              M = U0;
              break;
            case "focusin":
              Y = "focus", M = fr;
              break;
            case "focusout":
              Y = "blur", M = fr;
              break;
            case "beforeblur":
            case "afterblur":
              M = fr;
              break;
            case "click":
              if (n.button === 2) break e;
            case "auxclick":
            case "dblclick":
            case "mousedown":
            case "mousemove":
            case "mouseup":
            case "mouseout":
            case "mouseover":
            case "contextmenu":
              M = rd;
              break;
            case "drag":
            case "dragend":
            case "dragenter":
            case "dragexit":
            case "dragleave":
            case "dragover":
            case "dragstart":
            case "drop":
              M = E0;
              break;
            case "touchcancel":
            case "touchend":
            case "touchmove":
            case "touchstart":
              M = G0;
              break;
            case wd:
            case zd:
            case Md:
              M = T0;
              break;
            case Ad:
              M = Y0;
              break;
            case "scroll":
            case "scrollend":
              M = b0;
              break;
            case "wheel":
              M = Q0;
              break;
            case "copy":
            case "cut":
            case "paste":
              M = O0;
              break;
            case "gotpointercapture":
            case "lostpointercapture":
            case "pointercancel":
            case "pointerdown":
            case "pointermove":
            case "pointerout":
            case "pointerover":
            case "pointerup":
              M = sd;
              break;
            case "submit":
              M = L0;
              break;
            case "toggle":
            case "beforetoggle":
              M = Z0;
          }
          var I = (t & 4) !== 0, de = !I && (e === "scroll" || e === "scrollend"), T = I ? R !== null ? R + "Capture" : null : R;
          I = [];
          for (var C = D, z; C !== null; ) {
            var U = C;
            if (z = U.stateNode, U = U.tag, U !== 5 && U !== 26 && U !== 27 || z === null || T === null || (U = ka(C, T), U != null && I.push(
              Mu(C, U, z)
            )), de) break;
            C = C.return;
          }
          0 < I.length && (R = new M(
            R,
            Y,
            null,
            n,
            A
          ), H.push({ event: R, listeners: I }));
        }
      }
      if ((t & 7) === 0) {
        e: {
          if (M = e === "mouseover" || e === "pointerover", R = e === "mouseout" || e === "pointerout", M && n !== ar && (Y = n.relatedTarget || n.fromElement) && (Cl(Y) || Y[Il]))
            break e;
          (R || M) && (Y = A.window === A ? A : (M = A.ownerDocument) ? M.defaultView || M.parentWindow : window, R ? (M = n.relatedTarget || n.toElement, R = D, M = M ? Cl(M) : null, M !== null && (de = d(M), I = M.tag, M !== de || I !== 5 && I !== 27 && I !== 6) && (M = null)) : (R = null, M = D), R !== M && (I = rd, U = "onMouseLeave", T = "onMouseEnter", C = "mouse", (e === "pointerout" || e === "pointerover") && (I = sd, U = "onPointerLeave", T = "onPointerEnter", C = "pointer"), de = R == null ? Y : Pa(R), z = M == null ? Y : Pa(M), Y = new I(
            U,
            C + "leave",
            R,
            n,
            A
          ), Y.target = de, Y.relatedTarget = z, U = null, Cl(A) === D && (I = new I(
            T,
            C + "enter",
            M,
            n,
            A
          ), I.target = z, I.relatedTarget = de, U = I), de = U, I = R && M ? X(
            R,
            M,
            ky
          ) : null, R !== null && ip(
            H,
            Y,
            R,
            I,
            !1
          ), M !== null && de !== null && ip(
            H,
            de,
            M,
            I,
            !0
          )));
        }
        e: {
          if (R = D ? Pa(D) : window, M = R.nodeName && R.nodeName.toLowerCase(), M === "select" || M === "input" && R.type === "file")
            var K = yd;
          else if (vd(R))
            if (Sd)
              K = ny;
            else {
              K = ey;
              var he = W0;
            }
          else
            M = R.nodeName, !M || M.toLowerCase() !== "input" || R.type !== "checkbox" && R.type !== "radio" ? D && lr(D.elementType) && (K = yd) : K = ty;
          if (K && (K = K(e, D))) {
            hd(
              H,
              K,
              n,
              A
            );
            break e;
          }
          he && he(e, R, D);
        }
        switch (he = D ? Pa(D) : window, e) {
          case "focusin":
            (vd(he) || he.contentEditable === "true") && (aa = he, yr = D, iu = null);
            break;
          case "focusout":
            iu = yr = aa = null;
            break;
          case "mousedown":
            Sr = !0;
            break;
          case "contextmenu":
          case "mouseup":
          case "dragend":
            Sr = !1, Dd(H, n, A);
            break;
          case "selectionchange":
            if (ay) break;
          case "keydown":
          case "keyup":
            Dd(H, n, A);
        }
        var k;
        if (gr)
          e: {
            switch (e) {
              case "compositionstart":
                var ne = "onCompositionStart";
                break e;
              case "compositionend":
                ne = "onCompositionEnd";
                break e;
              case "compositionupdate":
                ne = "onCompositionUpdate";
                break e;
            }
            ne = void 0;
          }
        else
          la ? md(e, n) && (ne = "onCompositionEnd") : e === "keydown" && n.keyCode === 229 && (ne = "onCompositionStart");
        ne && (fd && n.locale !== "ko" && (la || ne !== "onCompositionStart" ? ne === "onCompositionEnd" && la && (k = id()) : (Qn = A, rr = "value" in Qn ? Qn.value : Qn.textContent, la = !0)), he = po(D, ne), 0 < he.length && (ne = new cd(
          ne,
          e,
          null,
          n,
          A
        ), H.push({ event: ne, listeners: he }), k ? ne.data = k : (k = pd(n), k !== null && (ne.data = k)))), (k = $0 ? I0(e, n) : J0(e, n)) && (ne = po(D, "onBeforeInput"), 0 < ne.length && (he = new cd(
          "onBeforeInput",
          "beforeinput",
          null,
          n,
          A
        ), H.push({
          event: he,
          listeners: ne
        }), he.data = k)), $y(
          H,
          e,
          D,
          n,
          A
        );
      }
      ap(H, t);
    });
  }
  function Mu(e, t, n) {
    return {
      instance: e,
      listener: t,
      currentTarget: n
    };
  }
  function po(e, t) {
    for (var n = t + "Capture", l = []; e !== null; ) {
      var u = e, i = u.stateNode;
      if (u = u.tag, u !== 5 && u !== 26 && u !== 27 || i === null || (u = ka(e, n), u != null && l.unshift(
        Mu(e, u, i)
      ), u = ka(e, t), u != null && l.push(
        Mu(e, u, i)
      )), e.tag === 3) return l;
      e = e.return;
    }
    return [];
  }
  function ky(e) {
    if (e === null) return null;
    do
      e = e.return;
    while (e && e.tag !== 5 && e.tag !== 27);
    return e || null;
  }
  function ip(e, t, n, l, u) {
    for (var i = t._reactName, f = []; n !== null && n !== l; ) {
      var g = n, y = g.alternate, D = g.stateNode;
      if (g = g.tag, y !== null && y === l) break;
      g !== 5 && g !== 26 && g !== 27 || D === null || (y = D, u ? (D = ka(n, i), D != null && f.unshift(
        Mu(n, D, y)
      )) : u || (D = ka(n, i), D != null && f.push(
        Mu(n, D, y)
      ))), n = n.return;
    }
    f.length !== 0 && e.push({ event: t, listeners: f });
  }
  var Wy = /\r\n?/g, eS = /\u0000|\uFFFD/g;
  function op(e) {
    return (typeof e == "string" ? e : "" + e).replace(Wy, `
`).replace(eS, "");
  }
  function rp(e, t) {
    return t = op(t), op(e) === t;
  }
  function we(e, t, n, l, u, i) {
    switch (n) {
      case "children":
        if (typeof l == "string")
          t === "body" || t === "textarea" && l === "" || ea(e, l);
        else if (typeof l == "number" || typeof l == "bigint")
          t !== "body" && ea(e, "" + l);
        else return;
        break;
      case "className":
        oi(e, "class", l);
        break;
      case "tabIndex":
        oi(e, "tabindex", l);
        break;
      case "dir":
      case "role":
      case "viewBox":
      case "width":
      case "height":
        oi(e, n, l);
        break;
      case "style":
        ld(e, l, i);
        return;
      case "data":
        if (t !== "object") {
          oi(e, "data", l);
          break;
        }
      case "src":
      case "href":
        if (l === "" && (t !== "a" || n !== "href")) {
          e.removeAttribute(n);
          break;
        }
        if (l == null || typeof l == "function" || typeof l == "symbol" || typeof l == "boolean") {
          e.removeAttribute(n);
          break;
        }
        l = ri(l), e.setAttribute(n, l);
        break;
      case "action":
      case "formAction":
        if (typeof l == "function") {
          e.setAttribute(
            n,
            "javascript:throw new Error('A React form was unexpectedly submitted. If you called form.submit() manually, consider using form.requestSubmit() instead. If you\\'re trying to use event.stopPropagation() in a submit event handler, consider also calling event.preventDefault().')"
          );
          break;
        } else
          typeof i == "function" && (n === "formAction" ? (t !== "input" && we(e, t, "name", u.name, u, null), we(
            e,
            t,
            "formEncType",
            u.formEncType,
            u,
            null
          ), we(
            e,
            t,
            "formMethod",
            u.formMethod,
            u,
            null
          ), we(
            e,
            t,
            "formTarget",
            u.formTarget,
            u,
            null
          )) : (we(e, t, "encType", u.encType, u, null), we(e, t, "method", u.method, u, null), we(e, t, "target", u.target, u, null)));
        if (l == null || typeof l == "symbol" || typeof l == "boolean") {
          e.removeAttribute(n);
          break;
        }
        l = ri(l), e.setAttribute(n, l);
        break;
      case "onClick":
        l != null && (e.onclick = nn);
        return;
      case "onScroll":
        l != null && pe("scroll", e);
        return;
      case "onScrollEnd":
        l != null && pe("scrollend", e);
        return;
      case "dangerouslySetInnerHTML":
        if (l != null) {
          if (typeof l != "object" || !("__html" in l))
            throw Error(c(61));
          if (n = l.__html, n != null) {
            if (u.children != null) throw Error(c(60));
            (i != null ? i.__html : void 0) !== n && (e.innerHTML = n);
          }
        }
        break;
      case "multiple":
        e.multiple = l && typeof l != "function" && typeof l != "symbol";
        break;
      case "muted":
        e.muted = l && typeof l != "function" && typeof l != "symbol";
        break;
      case "suppressContentEditableWarning":
      case "suppressHydrationWarning":
      case "defaultValue":
      case "defaultChecked":
      case "innerHTML":
      case "ref":
        break;
      case "autoFocus":
        break;
      case "xlinkHref":
        if (l == null || typeof l == "function" || typeof l == "boolean" || typeof l == "symbol") {
          e.removeAttribute("xlink:href");
          break;
        }
        n = ri(l), e.setAttributeNS(
          "http://www.w3.org/1999/xlink",
          "xlink:href",
          n
        );
        break;
      case "contentEditable":
      case "spellCheck":
      case "draggable":
      case "value":
      case "autoReverse":
      case "externalResourcesRequired":
      case "focusable":
      case "preserveAlpha":
        l != null && typeof l != "function" && typeof l != "symbol" ? e.setAttribute(n, l) : e.removeAttribute(n);
        break;
      case "inert":
      case "allowFullScreen":
      case "async":
      case "autoPlay":
      case "controls":
      case "credentialless":
      case "default":
      case "defer":
      case "disabled":
      case "disablePictureInPicture":
      case "disableRemotePlayback":
      case "formNoValidate":
      case "hidden":
      case "loop":
      case "noModule":
      case "noValidate":
      case "open":
      case "playsInline":
      case "readOnly":
      case "required":
      case "reversed":
      case "scoped":
      case "seamless":
      case "itemScope":
        l && typeof l != "function" && typeof l != "symbol" ? e.setAttribute(n, "") : e.removeAttribute(n);
        break;
      case "capture":
      case "download":
        l === !0 ? e.setAttribute(n, "") : l !== !1 && l != null && typeof l != "function" && typeof l != "symbol" ? e.setAttribute(n, l) : e.removeAttribute(n);
        break;
      case "cols":
      case "rows":
      case "size":
      case "span":
        l != null && typeof l != "function" && typeof l != "symbol" && !isNaN(l) && 1 <= l ? e.setAttribute(n, l) : e.removeAttribute(n);
        break;
      case "rowSpan":
      case "start":
        l == null || typeof l == "function" || typeof l == "symbol" || isNaN(l) ? e.removeAttribute(n) : e.setAttribute(n, l);
        break;
      case "popover":
        pe("beforetoggle", e), pe("toggle", e), ii(e, "popover", l);
        break;
      case "xlinkActuate":
        Cn(
          e,
          "http://www.w3.org/1999/xlink",
          "xlink:actuate",
          l
        );
        break;
      case "xlinkArcrole":
        Cn(
          e,
          "http://www.w3.org/1999/xlink",
          "xlink:arcrole",
          l
        );
        break;
      case "xlinkRole":
        Cn(
          e,
          "http://www.w3.org/1999/xlink",
          "xlink:role",
          l
        );
        break;
      case "xlinkShow":
        Cn(
          e,
          "http://www.w3.org/1999/xlink",
          "xlink:show",
          l
        );
        break;
      case "xlinkTitle":
        Cn(
          e,
          "http://www.w3.org/1999/xlink",
          "xlink:title",
          l
        );
        break;
      case "xlinkType":
        Cn(
          e,
          "http://www.w3.org/1999/xlink",
          "xlink:type",
          l
        );
        break;
      case "xmlBase":
        Cn(
          e,
          "http://www.w3.org/XML/1998/namespace",
          "xml:base",
          l
        );
        break;
      case "xmlLang":
        Cn(
          e,
          "http://www.w3.org/XML/1998/namespace",
          "xml:lang",
          l
        );
        break;
      case "xmlSpace":
        Cn(
          e,
          "http://www.w3.org/XML/1998/namespace",
          "xml:space",
          l
        );
        break;
      case "is":
        ii(e, "is", l);
        break;
      case "innerText":
      case "textContent":
        return;
      default:
        if (!(2 < n.length) || n[0] !== "o" && n[0] !== "O" || n[1] !== "n" && n[1] !== "N")
          n = S0.get(n) || n, ii(e, n, l);
        else return;
    }
    Ce = !0;
  }
  function ts(e, t, n, l, u, i) {
    switch (n) {
      case "style":
        ld(e, l, i);
        return;
      case "dangerouslySetInnerHTML":
        if (l != null) {
          if (typeof l != "object" || !("__html" in l))
            throw Error(c(61));
          if (n = l.__html, n != null) {
            if (u.children != null) throw Error(c(60));
            (i != null ? i.__html : void 0) !== n && (e.innerHTML = n);
          }
        }
        break;
      case "children":
        if (typeof l == "string") ea(e, l);
        else if (typeof l == "number" || typeof l == "bigint")
          ea(e, "" + l);
        else return;
        break;
      case "onScroll":
        l != null && pe("scroll", e);
        return;
      case "onScrollEnd":
        l != null && pe("scrollend", e);
        return;
      case "onClick":
        l != null && (e.onclick = nn);
        return;
      case "suppressContentEditableWarning":
      case "suppressHydrationWarning":
      case "innerHTML":
      case "ref":
        return;
      case "innerText":
      case "textContent":
        return;
      default:
        if (!Kf.hasOwnProperty(n))
          e: {
            if (n[0] === "o" && n[1] === "n" && (u = n.endsWith("Capture"), i = n.slice(2, u ? n.length - 7 : void 0), t = e[gt] || null, t = t != null ? t[n] : null, typeof t == "function" && e.removeEventListener(i, t, u), typeof l == "function")) {
              typeof t != "function" && t !== null && (n in e ? e[n] = null : e.hasAttribute(n) && e.removeAttribute(n)), e.addEventListener(i, l, u);
              break e;
            }
            Ce = !0, n in e ? e[n] = l : l === !0 ? e.setAttribute(n, "") : ii(e, n, l);
          }
        return;
    }
    Ce = !0;
  }
  function ut(e, t, n) {
    switch (t) {
      case "div":
      case "span":
      case "svg":
      case "path":
      case "a":
      case "g":
      case "p":
      case "li":
        break;
      case "img":
        pe("error", e), pe("load", e);
        var l = !1, u = !1, i;
        for (i in n)
          if (n.hasOwnProperty(i)) {
            var f = n[i];
            if (f != null)
              switch (i) {
                case "src":
                  l = !0;
                  break;
                case "srcSet":
                  u = !0;
                  break;
                case "children":
                case "dangerouslySetInnerHTML":
                  throw Error(c(137, t));
                default:
                  we(e, t, i, f, n, null);
              }
          }
        u && we(e, t, "srcSet", n.srcSet, n, null), l && we(e, t, "src", n.src, n, null);
        return;
      case "input":
        pe("invalid", e);
        var g = i = f = u = null, y = null, D = null;
        for (l in n)
          if (n.hasOwnProperty(l)) {
            var A = n[l];
            if (A != null)
              switch (l) {
                case "name":
                  u = A;
                  break;
                case "type":
                  f = A;
                  break;
                case "checked":
                  y = A;
                  break;
                case "defaultChecked":
                  D = A;
                  break;
                case "value":
                  i = A;
                  break;
                case "defaultValue":
                  g = A;
                  break;
                case "children":
                case "dangerouslySetInnerHTML":
                  if (A != null)
                    throw Error(c(137, t));
                  break;
                default:
                  we(e, t, l, A, n, null);
              }
          }
        Wf(
          e,
          i,
          g,
          y,
          D,
          f,
          u,
          !1
        );
        return;
      case "select":
        pe("invalid", e), l = f = i = null;
        for (u in n)
          if (n.hasOwnProperty(u) && (g = n[u], g != null))
            switch (u) {
              case "value":
                i = g;
                break;
              case "defaultValue":
                f = g;
                break;
              case "multiple":
                l = g;
              default:
                we(e, t, u, g, n, null);
            }
        t = i, n = f, e.multiple = !!l, t != null ? Wl(e, !!l, t, !1) : n != null && Wl(e, !!l, n, !0);
        return;
      case "textarea":
        pe("invalid", e), i = u = l = null;
        for (f in n)
          if (n.hasOwnProperty(f) && (g = n[f], g != null))
            switch (f) {
              case "value":
                l = g;
                break;
              case "defaultValue":
                u = g;
                break;
              case "children":
                i = g;
                break;
              case "dangerouslySetInnerHTML":
                if (g != null) throw Error(c(91));
                break;
              default:
                we(e, t, f, g, n, null);
            }
        td(e, l, u, i);
        return;
      case "option":
        for (y in n)
          if (n.hasOwnProperty(y) && (l = n[y], l != null))
            switch (y) {
              case "selected":
                e.selected = l && typeof l != "function" && typeof l != "symbol";
                break;
              default:
                we(e, t, y, l, n, null);
            }
        return;
      case "dialog":
        pe("beforetoggle", e), pe("toggle", e), pe("cancel", e), pe("close", e);
        break;
      case "iframe":
      case "object":
        pe("load", e);
        break;
      case "video":
      case "audio":
        for (l = 0; l < zu.length; l++)
          pe(zu[l], e);
        break;
      case "image":
        pe("error", e), pe("load", e);
        break;
      case "details":
        pe("toggle", e);
        break;
      case "embed":
      case "source":
      case "link":
        pe("error", e), pe("load", e);
      case "area":
      case "base":
      case "br":
      case "col":
      case "hr":
      case "keygen":
      case "meta":
      case "param":
      case "track":
      case "wbr":
      case "menuitem":
        for (D in n)
          if (n.hasOwnProperty(D) && (l = n[D], l != null))
            switch (D) {
              case "children":
              case "dangerouslySetInnerHTML":
                throw Error(c(137, t));
              default:
                we(e, t, D, l, n, null);
            }
        return;
      default:
        if (lr(t)) {
          for (A in n)
            n.hasOwnProperty(A) && (l = n[A], l !== void 0 && ts(
              e,
              t,
              A,
              l,
              n,
              void 0
            ));
          return;
        }
    }
    for (g in n)
      n.hasOwnProperty(g) && (l = n[g], l != null && we(e, t, g, l, n, null));
  }
  var tS = {};
  function nS(e, t, n, l) {
    switch (t) {
      case "div":
      case "span":
      case "svg":
      case "path":
      case "a":
      case "g":
      case "p":
      case "li":
        break;
      case "input":
        var u = null, i = null, f = null, g = null, y = null, D = null, A = null;
        for (M in n) {
          var H = n[M];
          if (n.hasOwnProperty(M) && H != null)
            switch (M) {
              case "checked":
                break;
              case "value":
                break;
              case "defaultValue":
                y = H;
              default:
                l.hasOwnProperty(M) || we(e, t, M, null, l, H);
            }
        }
        for (var R in l) {
          var M = l[R];
          if (H = n[R], l.hasOwnProperty(R) && (M != null || H != null))
            switch (R) {
              case "type":
                M !== H && (Ce = !0), i = M;
                break;
              case "name":
                M !== H && (Ce = !0), u = M;
                break;
              case "checked":
                M !== H && (Ce = !0), D = M;
                break;
              case "defaultChecked":
                M !== H && (Ce = !0), A = M;
                break;
              case "value":
                M !== H && (Ce = !0), f = M;
                break;
              case "defaultValue":
                M !== H && (Ce = !0), g = M;
                break;
              case "children":
              case "dangerouslySetInnerHTML":
                if (M != null)
                  throw Error(c(137, t));
                break;
              default:
                M !== H && we(
                  e,
                  t,
                  R,
                  M,
                  l,
                  H
                );
            }
        }
        tr(
          e,
          f,
          g,
          y,
          D,
          A,
          i,
          u
        );
        return;
      case "select":
        M = f = g = R = null;
        for (i in n)
          if (y = n[i], n.hasOwnProperty(i) && y != null)
            switch (i) {
              case "value":
                break;
              case "multiple":
                M = y;
              default:
                l.hasOwnProperty(i) || we(
                  e,
                  t,
                  i,
                  null,
                  l,
                  y
                );
            }
        for (u in l)
          if (i = l[u], y = n[u], l.hasOwnProperty(u) && (i != null || y != null))
            switch (u) {
              case "value":
                i !== y && (Ce = !0), R = i;
                break;
              case "defaultValue":
                i !== y && (Ce = !0), g = i;
                break;
              case "multiple":
                i !== y && (Ce = !0), f = i;
              default:
                i !== y && we(
                  e,
                  t,
                  u,
                  i,
                  l,
                  y
                );
            }
        t = g, n = f, l = M, R != null ? Wl(e, !!n, R, !1) : !!l != !!n && (t != null ? Wl(e, !!n, t, !0) : Wl(e, !!n, n ? [] : "", !1));
        return;
      case "textarea":
        M = R = null;
        for (g in n)
          if (u = n[g], n.hasOwnProperty(g) && u != null && !l.hasOwnProperty(g))
            switch (g) {
              case "value":
                break;
              case "children":
                break;
              default:
                we(e, t, g, null, l, u);
            }
        for (f in l)
          if (u = l[f], i = n[f], l.hasOwnProperty(f) && (u != null || i != null))
            switch (f) {
              case "value":
                u !== i && (Ce = !0), R = u;
                break;
              case "defaultValue":
                u !== i && (Ce = !0), M = u;
                break;
              case "children":
                break;
              case "dangerouslySetInnerHTML":
                if (u != null) throw Error(c(91));
                break;
              default:
                u !== i && we(e, t, f, u, l, i);
            }
        ed(e, R, M);
        return;
      case "option":
        for (var Y in n)
          if (R = n[Y], n.hasOwnProperty(Y) && R != null && !l.hasOwnProperty(Y))
            switch (Y) {
              case "selected":
                e.selected = !1;
                break;
              default:
                we(
                  e,
                  t,
                  Y,
                  null,
                  l,
                  R
                );
            }
        for (y in l)
          if (R = l[y], M = n[y], l.hasOwnProperty(y) && R !== M && (R != null || M != null))
            switch (y) {
              case "selected":
                R !== M && (Ce = !0), e.selected = R && typeof R != "function" && typeof R != "symbol";
                break;
              default:
                we(
                  e,
                  t,
                  y,
                  R,
                  l,
                  M
                );
            }
        return;
      case "img":
      case "link":
      case "area":
      case "base":
      case "br":
      case "col":
      case "embed":
      case "hr":
      case "keygen":
      case "meta":
      case "param":
      case "source":
      case "track":
      case "wbr":
      case "menuitem":
        for (var I in n)
          R = n[I], n.hasOwnProperty(I) && R != null && !l.hasOwnProperty(I) && we(e, t, I, null, l, R);
        for (D in l)
          if (R = l[D], M = n[D], l.hasOwnProperty(D) && R !== M && (R != null || M != null))
            switch (D) {
              case "children":
              case "dangerouslySetInnerHTML":
                if (R != null)
                  throw Error(c(137, t));
                break;
              default:
                we(
                  e,
                  t,
                  D,
                  R,
                  l,
                  M
                );
            }
        return;
      default:
        if (lr(t)) {
          for (var de in n)
            R = n[de], n.hasOwnProperty(de) && R !== void 0 && !l.hasOwnProperty(de) && ts(
              e,
              t,
              de,
              void 0,
              l,
              R
            );
          for (A in l)
            R = l[A], M = n[A], !l.hasOwnProperty(A) || R === M || R === void 0 && M === void 0 || ts(
              e,
              t,
              A,
              R,
              l,
              M
            );
          return;
        }
    }
    for (var T in n)
      R = n[T], n.hasOwnProperty(T) && R != null && !l.hasOwnProperty(T) && we(e, t, T, null, l, R);
    for (H in l)
      R = l[H], M = n[H], !l.hasOwnProperty(H) || R === M || R == null && M == null || we(e, t, H, R, l, M);
  }
  function cp(e) {
    switch (e) {
      case "css":
      case "script":
      case "font":
      case "img":
      case "image":
      case "input":
      case "link":
        return !0;
      default:
        return !1;
    }
  }
  function lS() {
    if (typeof performance.getEntriesByType == "function") {
      for (var e = 0, t = 0, n = performance.getEntriesByType("resource"), l = 0; l < n.length; l++) {
        var u = n[l], i = u.transferSize, f = u.initiatorType, g = u.duration;
        if (i && g && cp(f)) {
          for (f = 0, g = u.responseEnd, l += 1; l < n.length; l++) {
            var y = n[l], D = y.startTime;
            if (D > g) break;
            var A = y.transferSize, H = y.initiatorType;
            A && cp(H) && (y = y.responseEnd, f += A * (y < g ? 1 : (g - D) / (y - D)));
          }
          if (--l, t += 8 * (i + f) / (u.duration / 1e3), e++, 10 < e) break;
        }
      }
      if (0 < e) return t / e / 1e6;
    }
    return navigator.connection && (e = navigator.connection.downlink, typeof e == "number") ? e : 5;
  }
  var ns = null, ls = null;
  function Au(e) {
    return e.nodeType === 9 ? e : e.ownerDocument;
  }
  function sp(e) {
    switch (e) {
      case "http://www.w3.org/2000/svg":
        return 1;
      case "http://www.w3.org/1998/Math/MathML":
        return 2;
      default:
        return 0;
    }
  }
  function fp(e, t) {
    if (e === 0)
      switch (t) {
        case "svg":
          return 1;
        case "math":
          return 2;
        default:
          return 0;
      }
    return e === 1 && t === "foreignObject" ? 0 : e;
  }
  function dp(e, t, n, l) {
    return n = Au(
      n
    ).createElement(e), n[et] = l, n[gt] = t, ut(n, e, t), Ie(n), n;
  }
  function as(e, t) {
    return e === "textarea" || e === "noscript" || typeof t.children == "string" || typeof t.children == "number" || typeof t.children == "bigint" || typeof t.dangerouslySetInnerHTML == "object" && t.dangerouslySetInnerHTML !== null && t.dangerouslySetInnerHTML.__html != null;
  }
  var us = null;
  function aS() {
    var e = window.event;
    return e && e.type === "popstate" ? e === us ? !1 : (us = e, !0) : (us = null, !1);
  }
  var is = typeof setTimeout == "function" ? setTimeout : void 0, uS = typeof clearTimeout == "function" ? clearTimeout : void 0, gp = typeof Promise == "function" ? Promise : void 0, mp = typeof requestAnimationFrame == "function" ? requestAnimationFrame : is, iS = typeof queueMicrotask == "function" ? queueMicrotask : typeof gp < "u" ? function(e) {
    return gp.resolve(null).then(e).catch(oS);
  } : is;
  function oS(e) {
    setTimeout(function() {
      throw e;
    });
  }
  function sl(e) {
    return e === "head";
  }
  function pp(e, t) {
    var n = t, l = 0;
    do {
      var u = n.nextSibling;
      if (e.removeChild(n), u && u.nodeType === 8)
        if (n = u.data, n === "/$" || n === "/&") {
          if (l === 0) {
            e.removeChild(u), Va(t);
            return;
          }
          l--;
        } else if (n === "$" || n === "$?" || n === "$~" || n === "$!" || n === "&")
          l++;
        else if (n === "html")
          ms(
            e.ownerDocument.documentElement
          );
        else if (n === "head") {
          n = e.ownerDocument.head, ms(n);
          for (var i = n.firstChild; i; ) {
            var f = i.nextSibling, g = i.nodeName;
            i[Ja] || g === "SCRIPT" || g === "STYLE" || g === "LINK" && i.rel.toLowerCase() === "stylesheet" || n.removeChild(i), i = f;
          }
        } else
          n === "body" && ms(e.ownerDocument.body);
      n = u;
    } while (n);
    Va(t);
  }
  function vp(e, t) {
    var n = e;
    e = 0;
    do {
      var l = n.nextSibling;
      if (n.nodeType === 1 ? t ? (n._stashedDisplay = n.style.display, n.style.display = "none") : (n.style.display = n._stashedDisplay || "", n.getAttribute("style") === "" && n.removeAttribute("style")) : n.nodeType === 3 && (t ? (n._stashedText = n.nodeValue, n.nodeValue = "") : n.nodeValue = n._stashedText || ""), l && l.nodeType === 8)
        if (n = l.data, n === "/$") {
          if (e === 0) break;
          e--;
        } else
          n !== "$" && n !== "$?" && n !== "$~" && n !== "$!" || e++;
      n = l;
    } while (n);
  }
  function hp(e, t, n) {
    if (t = CSS.escape(t) !== t ? "r-" + btoa(t).replace(/=/g, "") : t, e.style.viewTransitionName = t, n != null && (e.style.viewTransitionClass = n), n = getComputedStyle(e), n.display === "inline") {
      if (t = e.getClientRects(), t.length === 1) var l = 1;
      else
        for (var u = l = 0; u < t.length; u++) {
          var i = t[u];
          0 < i.width && 0 < i.height && l++;
        }
      l === 1 && (e = e.style, e.display = t.length === 1 ? "inline-block" : "block", e.marginTop = "-" + n.paddingTop, e.marginBottom = "-" + n.paddingBottom);
    }
  }
  function yp(e, t) {
    e = e.style, t = t.style;
    var n = t != null ? t.hasOwnProperty("viewTransitionName") ? t.viewTransitionName : t.hasOwnProperty("view-transition-name") ? t["view-transition-name"] : null : null;
    e.viewTransitionName = n == null || typeof n == "boolean" ? "" : ("" + n).trim(), n = t != null ? t.hasOwnProperty("viewTransitionClass") ? t.viewTransitionClass : t.hasOwnProperty("view-transition-class") ? t["view-transition-class"] : null : null, e.viewTransitionClass = n == null || typeof n == "boolean" ? "" : ("" + n).trim(), e.display === "inline-block" && (t == null ? e.display = e.margin = "" : (n = t.display, e.display = n == null || typeof n == "boolean" ? "" : n, n = t.margin, n != null ? e.margin = n : (n = t.hasOwnProperty("marginTop") ? t.marginTop : t["margin-top"], e.marginTop = n == null || typeof n == "boolean" ? "" : n, t = t.hasOwnProperty("marginBottom") ? t.marginBottom : t["margin-bottom"], e.marginBottom = t == null || typeof t == "boolean" ? "" : t)));
  }
  function rS(e, t, n) {
    return n = n.ownerDocument.defaultView, {
      rect: e,
      abs: t.position === "absolute" || t.position === "fixed",
      clip: t.clipPath !== "none" || t.overflow !== "visible" || t.filter !== "none" || t.mask !== "none" || t.mask !== "none" || t.borderRadius !== "0px",
      view: 0 <= e.bottom && 0 <= e.right && e.top <= n.innerHeight && e.left <= n.innerWidth
    };
  }
  function os(e) {
    var t = e.getBoundingClientRect(), n = getComputedStyle(e);
    return rS(t, n, e);
  }
  function cS(e) {
    return e.documentElement.clientHeight;
  }
  function sS(e) {
    this.addEventListener("load", e), this.addEventListener("error", e);
  }
  function fS(e, t, n, l, u, i, f, g, y) {
    var D = t.nodeType === 9 ? t : t.ownerDocument;
    try {
      var A = D.startViewTransition({
        update: function() {
          var R = D.defaultView, M = R.navigation && R.navigation.transition, Y = D.fonts.status;
          l();
          var I = [];
          if (Y === "loaded" && (cS(D), D.fonts.status === "loading" && I.push(D.fonts.ready)), Y = I.length, e !== null)
            for (var de = e.suspenseyImages, T = 0, C = 0; C < de.length; C++) {
              var z = de[C];
              if (!z.complete) {
                var U = z.getBoundingClientRect();
                if (0 < U.bottom && 0 < U.right && U.top < R.innerHeight && U.left < R.innerWidth) {
                  if (T += Bp(z), T > yo) {
                    I.length = Y;
                    break;
                  }
                  z = new Promise(
                    sS.bind(z)
                  ), I.push(z);
                }
              }
            }
          if (0 < I.length)
            return R = Promise.race([
              Promise.all(I),
              new Promise(function(K) {
                return setTimeout(K, 500);
              })
            ]).then(u, u), (M ? Promise.allSettled([M.finished, R]) : R).then(i, i);
          if (u(), M)
            return M.finished.then(
              i,
              i
            );
          i();
        },
        types: n
      });
      D.__reactViewTransition = A;
      var H = [];
      return A.ready.then(
        function() {
          for (var R = D.documentElement.getAnimations({
            subtree: !0
          }), M = 0; M < R.length; M++) {
            var Y = R[M], I = Y.effect, de = I.pseudoElement;
            if (de != null && de.startsWith("::view-transition")) {
              H.push(Y), Y = I.getKeyframes();
              for (var T = de = void 0, C = !0, z = 0; z < Y.length; z++) {
                var U = Y[z], K = U.width;
                if (de === void 0) de = K;
                else if (de !== K) {
                  C = !1;
                  break;
                }
                if (K = U.height, T === void 0) T = K;
                else if (T !== K) {
                  C = !1;
                  break;
                }
                delete U.width, delete U.height, U.transform === "none" && delete U.transform;
              }
              C && de !== void 0 && T !== void 0 && (I.setKeyframes(Y), C = getComputedStyle(
                I.target,
                I.pseudoElement
              ), C.width !== de || C.height !== T) && (C = Y[0], C.width = de, C.height = T, C = Y[Y.length - 1], C.width = de, C.height = T, I.setKeyframes(Y));
            }
          }
          f();
        },
        function(R) {
          D.__reactViewTransition === A && (D.__reactViewTransition = null);
          try {
            if (typeof R == "object" && R !== null)
              switch (R.name) {
                case "InvalidStateError":
                  (R.message === "View transition was skipped because document visibility state is hidden." || R.message === "Skipping view transition because document visibility state has become hidden." || R.message === "Skipping view transition because viewport size changed." || R.message === "Transition was aborted because of invalid state") && (R = null);
              }
            R !== null && y(R);
          } finally {
            l(), u(), f();
          }
        }
      ), A.finished.finally(function() {
        for (var R = 0; R < H.length; R++)
          H[R].cancel();
        D.__reactViewTransition === A && (D.__reactViewTransition = null), g();
      }), A;
    } catch {
      return l(), u(), f(), null;
    }
  }
  function Xl(e, t) {
    this._scope = document.documentElement, this._selector = "::view-transition-" + e + "(" + t + ")";
  }
  Xl.prototype.animate = function(e, t) {
    return t = typeof t == "number" ? { duration: t } : q({}, t), t.pseudoElement = this._selector, this._scope.animate(e, t);
  }, Xl.prototype.getAnimations = function() {
    for (var e = this._scope, t = this._selector, n = e.getAnimations({ subtree: !0 }), l = [], u = 0; u < n.length; u++) {
      var i = n[u].effect;
      i !== null && i.target === e && i.pseudoElement === t && l.push(n[u]);
    }
    return l;
  }, Xl.prototype.getComputedStyle = function() {
    return getComputedStyle(this._scope, this._selector);
  };
  function Sp(e) {
    return {
      name: e,
      group: new Xl("group", e),
      imagePair: new Xl("image-pair", e),
      old: new Xl("old", e),
      new: new Xl("new", e)
    };
  }
  function zt(e) {
    this._fragmentFiber = e, this._observers = this._eventListeners = null;
  }
  zt.prototype.addEventListener = function(e, t, n) {
    var l = null, u = null;
    if (!(n != null && typeof n != "boolean" && (l = n.signal || null, l !== null && l.aborted))) {
      this._eventListeners === null && (this._eventListeners = []);
      var i = this._eventListeners;
      if (bp(i, e, t, n) === -1) {
        var f = this, g = t;
        n != null && typeof n != "boolean" && n.once === !0 && (g = function(y) {
          f.removeEventListener(
            e,
            t,
            n
          ), typeof t == "function" ? t.call(this, y) : t.handleEvent(y);
        }), l !== null && (u = f.removeEventListener.bind(
          f,
          e,
          t,
          n
        ), l.addEventListener("abort", u, { once: !0 }), u = l.removeEventListener.bind(l, "abort", u)), l = Ma(n), i.push({
          type: e,
          listener: t,
          optionsOrUseCapture: n,
          attachedListener: g,
          cleanup: u
        }), h(
          this._fragmentFiber.child,
          !1,
          dS,
          e,
          g,
          l
        );
      }
      this._eventListeners = i;
    }
  };
  function dS(e, t, n, l) {
    return L(e).addEventListener(
      t,
      n,
      l
    ), !1;
  }
  zt.prototype.removeEventListener = function(e, t, n) {
    var l = this._eventListeners;
    if (l !== null && (t = bp(
      l,
      e,
      t,
      n
    ), t !== -1)) {
      var u = l[t];
      n = u.attachedListener;
      var i = u.cleanup;
      u = Ma(u.optionsOrUseCapture), h(
        this._fragmentFiber.child,
        !1,
        gS,
        e,
        n,
        u
      ), l.splice(t, 1), i !== null && i();
    }
  };
  function gS(e, t, n, l) {
    return L(e).removeEventListener(
      t,
      n,
      l
    ), !1;
  }
  function Ma(e) {
    return e != null && typeof e != "boolean" && (e.once === !0 || e.signal instanceof AbortSignal) ? { capture: e.capture, passive: e.passive } : e;
  }
  function _p(e) {
    return e == null ? "c=0" : typeof e == "boolean" ? "c=" + (e ? "1" : "0") : "c=" + (e.capture ? "1" : "0");
  }
  function bp(e, t, n, l) {
    if (e.length === 0) return -1;
    l = _p(l);
    for (var u = 0; u < e.length; u++) {
      var i = e[u];
      if (i.type === t && i.listener === n && _p(i.optionsOrUseCapture) === l)
        return u;
    }
    return -1;
  }
  zt.prototype.dispatchEvent = function(e) {
    var t = _(
      this._fragmentFiber
    );
    if (t === null) return !0;
    t = L(t);
    var n = this._eventListeners;
    if (n !== null && 0 < n.length || !e.bubbles) {
      var l = t.nodeType === 9 ? t.createComment("") : document.createTextNode("");
      if (n)
        for (var u = 0; u < n.length; u++) {
          var i = n[u];
          l.addEventListener(
            i.type,
            i.attachedListener,
            Ma(i.optionsOrUseCapture)
          );
        }
      if (t.appendChild(l), e = l.dispatchEvent(e), n)
        for (u = 0; u < n.length; u++)
          i = n[u], l.removeEventListener(
            i.type,
            i.attachedListener,
            Ma(i.optionsOrUseCapture)
          );
      return t.removeChild(l), e;
    }
    return t.dispatchEvent(e);
  }, zt.prototype.focus = function(e) {
    h(
      this._fragmentFiber.child,
      !0,
      Cp,
      e,
      void 0,
      void 0
    );
  };
  function Cp(e, t) {
    return e.tag === 6 ? !1 : (e = L(e), RS(e, t));
  }
  zt.prototype.focusLast = function(e) {
    var t = [];
    h(
      this._fragmentFiber.child,
      !0,
      rs,
      t,
      void 0,
      void 0
    );
    for (var n = t.length - 1; 0 <= n && !Cp(t[n], e); n--) ;
  };
  function rs(e, t) {
    return t.push(e), !1;
  }
  zt.prototype.blur = function() {
    var e = _(
      this._fragmentFiber
    );
    e !== null && (e = L(e), e = Au(e).activeElement, e !== null && h(
      this._fragmentFiber.child,
      !1,
      mS,
      e,
      void 0,
      void 0
    ));
  };
  function mS(e, t) {
    return e.tag === 6 ? !1 : (e = L(e), e === t || e.contains(t) ? (t.blur(), !0) : !1);
  }
  zt.prototype.observeUsing = function(e) {
    this._observers === null && (this._observers = /* @__PURE__ */ new Set()), this._observers.add(e), h(
      this._fragmentFiber.child,
      !1,
      pS,
      e,
      void 0,
      void 0
    );
  };
  function pS(e, t) {
    return e.tag === 6 || (e = L(e), t.observe(e)), !1;
  }
  zt.prototype.unobserveUsing = function(e) {
    var t = this._observers;
    if (t !== null && t.has(e)) {
      t.delete(e), h(
        this._fragmentFiber.child,
        !1,
        vS,
        e,
        void 0,
        void 0
      );
      for (var n = t = 0; n < It.length; n++) {
        var l = It[n];
        l.fragmentInstance === this && l.observer === e ? e.unobserve(l.instance) : It[t++] = l;
      }
      It.length = t;
    }
  };
  function vS(e, t) {
    return e.tag === 6 || (e = L(e), t.unobserve(e)), !1;
  }
  var It = [], cs = !1;
  function hS(e, t, n) {
    It.push({
      fragmentInstance: e,
      observer: t,
      instance: n
    }), cs || (cs = !0, TS(function() {
      cs = !1;
      var l = It;
      It = [];
      for (var u = 0; u < l.length; u++) {
        var i = l[u];
        i.observer.unobserve(i.instance);
      }
    }));
  }
  zt.prototype.getClientRects = function() {
    var e = [];
    return h(
      this._fragmentFiber.child,
      !1,
      yS,
      e,
      void 0,
      void 0
    ), e;
  };
  function yS(e, t) {
    if (e.tag === 6) {
      e = e.stateNode;
      var n = e.ownerDocument.createRange();
      n.selectNodeContents(e), t.push.apply(t, n.getClientRects());
    } else
      e = L(e), t.push.apply(t, e.getClientRects());
    return !1;
  }
  zt.prototype.getRootNode = function(e) {
    var t = _(
      this._fragmentFiber
    );
    return t === null ? this : L(t).getRootNode(e);
  }, zt.prototype.compareDocumentPosition = function(e) {
    var t = _(
      this._fragmentFiber
    );
    if (t === null) return Node.DOCUMENT_POSITION_DISCONNECTED;
    var n = [];
    h(
      this._fragmentFiber.child,
      !1,
      rs,
      n,
      void 0,
      void 0
    );
    var l = L(t);
    if (n.length === 0) {
      if (n = l, O(this._fragmentFiber)) {
        e: {
          for (t = this._fragmentFiber.return; t !== null; ) {
            if (t.tag === 4) {
              t = t.stateNode.containerInfo;
              break e;
            }
            if (t.tag === 3 || t.tag === 5 || t.tag === 27)
              break;
            t = t.return;
          }
          t = null;
        }
        t != null && (n = t);
      }
      t = this._fragmentFiber;
      var u = l = n.compareDocumentPosition(e);
      return n === e ? u = Node.DOCUMENT_POSITION_CONTAINS : l & Node.DOCUMENT_POSITION_CONTAINED_BY && (n = N(t)[1], n === null ? u = Node.DOCUMENT_POSITION_PRECEDING : (e = L(n).compareDocumentPosition(
        e
      ), u = e === 0 || e & Node.DOCUMENT_POSITION_FOLLOWING ? Node.DOCUMENT_POSITION_FOLLOWING : Node.DOCUMENT_POSITION_PRECEDING)), u |= Node.DOCUMENT_POSITION_IMPLEMENTATION_SPECIFIC;
    }
    t = L(n[0]), u = L(n[n.length - 1]);
    var i = O(this._fragmentFiber) ? t.parentElement : l;
    if (i == null)
      return Node.DOCUMENT_POSITION_DISCONNECTED;
    l = i.compareDocumentPosition(t) & Node.DOCUMENT_POSITION_CONTAINED_BY, i = i.compareDocumentPosition(u) & Node.DOCUMENT_POSITION_CONTAINED_BY;
    var f = t.compareDocumentPosition(e), g = u.compareDocumentPosition(e), y = f & Node.DOCUMENT_POSITION_CONTAINED_BY || g & Node.DOCUMENT_POSITION_CONTAINED_BY;
    return g = l && i && f & Node.DOCUMENT_POSITION_FOLLOWING && g & Node.DOCUMENT_POSITION_PRECEDING, t = l && t === e || i && u === e || y || g ? Node.DOCUMENT_POSITION_CONTAINED_BY : !l && t === e || !i && u === e ? Node.DOCUMENT_POSITION_IMPLEMENTATION_SPECIFIC : f, t & Node.DOCUMENT_POSITION_DISCONNECTED || t & Node.DOCUMENT_POSITION_IMPLEMENTATION_SPECIFIC || SS(
      t,
      this._fragmentFiber,
      n[0],
      n[n.length - 1],
      e
    ) ? t : Node.DOCUMENT_POSITION_IMPLEMENTATION_SPECIFIC;
  };
  function SS(e, t, n, l, u) {
    var i = Cl(u);
    if (e & Node.DOCUMENT_POSITION_CONTAINED_BY) {
      if (n = !!i)
        e: {
          for (; i !== null; ) {
            if (i.tag === 7 && (i === t || i.alternate === t)) {
              n = !0;
              break e;
            }
            i = i.return;
          }
          n = !1;
        }
      return n;
    }
    if (e & Node.DOCUMENT_POSITION_CONTAINS) {
      if (i === null)
        return i = u.ownerDocument, u === i || u === i.documentElement || u === i.body;
      e: {
        for (i = t, t = _(t); i !== null; ) {
          if (!(i.tag !== 5 && i.tag !== 3 && i.tag !== 27 || i !== t && i.alternate !== t)) {
            i = !0;
            break e;
          }
          i = i.return;
        }
        i = !1;
      }
      return i;
    }
    return e & Node.DOCUMENT_POSITION_PRECEDING ? ((t = !!i) && !(t = i === n) && (t = X(
      n,
      i,
      V
    ), t === null ? t = !1 : (h(
      t,
      !0,
      Q,
      i,
      n
    ), i = B, B = null, t = i !== null)), t) : e & Node.DOCUMENT_POSITION_FOLLOWING ? ((t = !!i) && !(t = i === l) && (t = X(
      l,
      i,
      V
    ), t === null ? t = !1 : (h(
      t,
      !0,
      te,
      i,
      l
    ), i = B, $ = B = null, t = i !== null)), t) : !1;
  }
  function Ep(e, t) {
    var n = e.ownerDocument.createRange();
    n.selectNodeContents(e), e = n.getBoundingClientRect(), window.scrollTo(
      window.scrollX + e.left,
      t ? window.scrollY + e.top : window.scrollY + e.bottom - window.innerHeight
    );
  }
  zt.prototype.scrollIntoView = function(e) {
    if (typeof e == "object") throw Error(c(566));
    var t = [];
    h(
      this._fragmentFiber.child,
      !1,
      rs,
      t,
      void 0,
      void 0
    );
    var n = e !== !1;
    if (t.length === 0) {
      var l = N(
        this._fragmentFiber
      );
      if (l = n ? l[1] || l[0] || _(this._fragmentFiber) : l[0] || l[1], l === null) return;
      if (l.tag === 6) {
        e = L(l), Ep(e, n);
        return;
      }
      if (l = L(l), l.nodeType !== 9) {
        if (l.nodeType === 11) {
          n = "host" in l ? l.host : null, n !== null && n.scrollIntoView(e);
          return;
        }
        l.scrollIntoView(e);
      }
    }
    for (l = n ? t.length - 1 : 0; l !== (n ? -1 : t.length); ) {
      var u = t[l];
      u.tag === 6 ? (u = L(u), Ep(u, n)) : L(u).scrollIntoView(e), l += n ? -1 : 1;
    }
  };
  function _S(e, t) {
    return e = L(e), xp(e, t), !1;
  }
  function xp(e, t) {
    e.reactFragments == null && (e.reactFragments = /* @__PURE__ */ new Set()), e.reactFragments.add(t);
  }
  function Rp(e, t) {
    var n = t._eventListeners;
    if (n !== null)
      for (var l = 0; l < n.length; l++) {
        var u = n[l];
        e.addEventListener(
          u.type,
          u.attachedListener,
          Ma(u.optionsOrUseCapture)
        );
      }
    e.nodeType !== 3 && (n = t._observers, n !== null && n.forEach(function(i) {
      for (var f = 0, g = 0; g < It.length; g++) {
        var y = It[g];
        (y.fragmentInstance !== t || y.observer !== i || y.instance !== e) && (It[f++] = y);
      }
      It.length = f, i.observe(e);
    }), xp(e, t));
  }
  function bS(e, t) {
    var n = t._eventListeners;
    if (n !== null)
      for (var l = 0; l < n.length; l++) {
        var u = n[l];
        e.removeEventListener(
          u.type,
          u.attachedListener,
          Ma(u.optionsOrUseCapture)
        );
      }
    e.nodeType !== 3 && (n = t._observers, n !== null && n.forEach(function(i) {
      typeof i.rootMargin == "string" ? hS(
        t,
        i,
        e
      ) : i.unobserve(e);
    }), e.reactFragments != null && e.reactFragments.delete(t));
  }
  function ss(e) {
    var t = e.firstChild;
    for (t && t.nodeType === 10 && (t = t.nextSibling); t; ) {
      var n = t;
      switch (t = t.nextSibling, n.nodeName) {
        case "HTML":
        case "HEAD":
        case "BODY":
          ss(n), ui(n);
          continue;
        case "SCRIPT":
        case "STYLE":
          continue;
        case "LINK":
          if (n.rel.toLowerCase() === "stylesheet") continue;
      }
      e.removeChild(n);
    }
  }
  function CS(e, t, n, l) {
    for (; e.nodeType === 1; ) {
      var u = n;
      if (e.nodeName.toLowerCase() !== t.toLowerCase()) {
        if (!l && (e.nodeName !== "INPUT" || e.type !== "hidden"))
          break;
      } else if (l) {
        if (!e[Ja])
          switch (t) {
            case "meta":
              if (!e.hasAttribute("itemprop")) break;
              return e;
            case "link":
              if (i = e.getAttribute("rel"), i === "stylesheet" && e.hasAttribute("data-precedence"))
                break;
              if (i !== u.rel || e.getAttribute("href") !== (u.href == null || u.href === "" ? null : u.href) || e.getAttribute("crossorigin") !== (u.crossOrigin == null ? null : u.crossOrigin) || e.getAttribute("title") !== (u.title == null ? null : u.title))
                break;
              return e;
            case "style":
              if (e.hasAttribute("data-precedence")) break;
              return e;
            case "script":
              if (i = e.getAttribute("src"), (i !== (u.src == null ? null : u.src) || e.getAttribute("type") !== (u.type == null ? null : u.type) || e.getAttribute("crossorigin") !== (u.crossOrigin == null ? null : u.crossOrigin)) && i && e.hasAttribute("async") && !e.hasAttribute("itemprop"))
                break;
              return e;
            default:
              return e;
          }
      } else if (t === "input" && e.type === "hidden") {
        var i = u.name == null ? null : "" + u.name;
        if (u.type === "hidden" && e.getAttribute("name") === i)
          return e;
      } else return e;
      if (e = Gt(e.nextSibling), e === null) break;
    }
    return null;
  }
  function ES(e, t, n) {
    if (t === "") return null;
    for (; e.nodeType !== 3; )
      if ((e.nodeType !== 1 || e.nodeName !== "INPUT" || e.type !== "hidden") && !n || (e = Gt(e.nextSibling), e === null)) return null;
    return e;
  }
  function Tp(e, t) {
    for (; e.nodeType !== 8; )
      if ((e.nodeType !== 1 || e.nodeName !== "INPUT" || e.type !== "hidden") && !t || (e = Gt(e.nextSibling), e === null)) return null;
    return e;
  }
  function fs(e) {
    return e.data === "$?" || e.data === "$~";
  }
  function ds(e) {
    return e.data === "$!" || e.data === "$?" && e.ownerDocument.readyState !== "loading";
  }
  function xS(e, t) {
    var n = e.ownerDocument;
    if (e.data === "$~") e._reactRetry = t;
    else if (e.data !== "$?" || n.readyState !== "loading")
      t();
    else {
      var l = function() {
        t(), n.removeEventListener("DOMContentLoaded", l);
      };
      n.addEventListener("DOMContentLoaded", l), e._reactRetry = l;
    }
  }
  function Gt(e) {
    for (; e != null; e = e.nextSibling) {
      var t = e.nodeType;
      if (t === 1 || t === 3) break;
      if (t === 8) {
        if (t = e.data, t === "$" || t === "$!" || t === "$?" || t === "$~" || t === "&" || t === "F!" || t === "F")
          break;
        if (t === "/$" || t === "/&") return null;
      }
    }
    return e;
  }
  var gs = null;
  function Dp(e) {
    e = e.nextSibling;
    for (var t = 0; e; ) {
      if (e.nodeType === 8) {
        var n = e.data;
        if (n === "/$" || n === "/&") {
          if (t === 0)
            return Gt(e.nextSibling);
          t--;
        } else
          n !== "$" && n !== "$!" && n !== "$?" && n !== "$~" && n !== "&" || t++;
      }
      e = e.nextSibling;
    }
    return null;
  }
  function Op(e) {
    e = e.previousSibling;
    for (var t = 0; e; ) {
      if (e.nodeType === 8) {
        var n = e.data;
        if (n === "$" || n === "$!" || n === "$?" || n === "$~" || n === "&") {
          if (t === 0) return e;
          t--;
        } else n !== "/$" && n !== "/&" || t++;
      }
      e = e.previousSibling;
    }
    return null;
  }
  function RS(e, t) {
    function n() {
      l = !0;
    }
    if (e.ownerDocument.activeElement === e) return !0;
    var l = !1;
    try {
      e.ownerDocument.addEventListener("focus", n, !0), (e.focus || HTMLElement.prototype.focus).call(e, t);
    } finally {
      e.ownerDocument.removeEventListener("focus", n, !0);
    }
    return l;
  }
  function TS(e) {
    mp(function() {
      mp(function(t) {
        return e(t);
      });
    });
  }
  function wp(e, t, n) {
    switch (t = Au(n), e) {
      case "html":
        if (e = t.documentElement, !e) throw Error(c(452));
        return e;
      case "head":
        if (e = t.head, !e) throw Error(c(453));
        return e;
      case "body":
        if (e = t.body, !e) throw Error(c(454));
        return e;
      default:
        throw Error(c(451));
    }
  }
  function zp(e, t, n) {
    for (var l in n) {
      var u = n[l];
      n.hasOwnProperty(l) && u != null && we(e, t, l, null, tS, u);
    }
    n.dangerouslySetInnerHTML != null && (e.textContent = ""), e.onclick === nn && (e.onclick = null), ui(e);
  }
  function ms(e) {
    for (var t = e.attributes; t.length; )
      e.removeAttributeNode(t[0]);
    ui(e);
  }
  var qt = /* @__PURE__ */ new Map(), Mp = /* @__PURE__ */ new Set();
  function Nu(e) {
    if (typeof e.getRootNode == "function") {
      var t = e.getRootNode();
      if (t.nodeType === 9 || t.nodeType === 11) return t;
    }
    return e.nodeType === 9 ? e : e.ownerDocument;
  }
  var Un = oe.d;
  oe.d = {
    f: DS,
    r: OS,
    D: wS,
    C: zS,
    L: MS,
    m: AS,
    X: jS,
    S: NS,
    M: US
  };
  function DS() {
    var e = Un.f(), t = ro();
    return e || t;
  }
  function OS(e) {
    var t = Jl(e);
    t !== null && t.tag === 5 && t.type === "form" ? Ng(t) : Un.r(e);
  }
  var Aa = typeof document > "u" ? null : document;
  function Ap(e, t, n) {
    var l = Aa;
    if (l && typeof t == "string" && t) {
      var u = Nt(t);
      u = 'link[rel="' + e + '"][href="' + u + '"]', typeof n == "string" && (u += '[crossorigin="' + n + '"]'), Mp.has(u) || (Mp.add(u), e = { rel: e, crossOrigin: n, href: t }, l.querySelector(u) === null && (t = l.createElement("link"), ut(t, "link", e), Ie(t), l.head.appendChild(t)));
    }
  }
  function wS(e) {
    Un.D(e), Ap("dns-prefetch", e, null);
  }
  function zS(e, t) {
    Un.C(e, t), Ap("preconnect", e, t);
  }
  function MS(e, t, n) {
    Un.L(e, t, n);
    var l = Aa;
    if (l && e && t) {
      var u = 'link[rel="preload"][as="' + Nt(t) + '"]';
      t === "image" && n && n.imageSrcSet ? (u += '[imagesrcset="' + Nt(
        n.imageSrcSet
      ) + '"]', typeof n.imageSizes == "string" && (u += '[imagesizes="' + Nt(
        n.imageSizes
      ) + '"]')) : u += '[href="' + Nt(e) + '"]';
      var i = u;
      switch (t) {
        case "style":
          i = Na(e);
          break;
        case "script":
          i = ja(e);
      }
      if (!(qt.has(i) || (e = q(
        {
          rel: "preload",
          href: t === "image" && n && n.imageSrcSet ? void 0 : e,
          as: t
        },
        n
      ), qt.set(i, e), l.querySelector(u) !== null || t === "style" && l.querySelector(ju(i)) || t === "script" && l.querySelector(Uu(i))))) {
        var f = l.createElement("link");
        ut(f, "link", e), t === "style" && (f[ai] = !0, f.onload = f.onerror = function() {
          Ff(f);
        }), Ie(f), l.head.appendChild(f);
      }
    }
  }
  function AS(e, t) {
    Un.m(e, t);
    var n = Aa;
    if (n && e) {
      var l = t && typeof t.as == "string" ? t.as : "script", u = 'link[rel="modulepreload"][as="' + Nt(l) + '"][href="' + Nt(e) + '"]', i = u;
      switch (l) {
        case "audioworklet":
        case "paintworklet":
        case "serviceworker":
        case "sharedworker":
        case "worker":
        case "script":
          i = ja(e);
      }
      if (!qt.has(i) && (e = q({ rel: "modulepreload", href: e }, t), qt.set(i, e), n.querySelector(u) === null)) {
        switch (l) {
          case "audioworklet":
          case "paintworklet":
          case "serviceworker":
          case "sharedworker":
          case "worker":
          case "script":
            if (n.querySelector(Uu(i)))
              return;
        }
        l = n.createElement("link"), ut(l, "link", e), Ie(l), n.head.appendChild(l);
      }
    }
  }
  function NS(e, t, n) {
    Un.S(e, t, n);
    var l = Aa;
    if (l && e) {
      var u = Pl(l).hoistableStyles, i = Na(e);
      t = t || "default";
      var f = u.get(i);
      if (!f) {
        var g = { loading: 0, preload: null };
        if (f = l.querySelector(
          ju(i)
        ))
          g.loading = 5;
        else {
          e = q(
            { rel: "stylesheet", href: e, "data-precedence": t },
            n
          ), (n = qt.get(i)) && ps(e, n);
          var y = f = l.createElement("link");
          Ie(y), ut(y, "link", e), y._p = new Promise(function(D, A) {
            y.onload = D, y.onerror = A;
          }), y.addEventListener("load", function() {
            g.loading |= 1;
          }), y.addEventListener("error", function() {
            g.loading |= 2;
          }), g.loading |= 4, vo(f, t, l);
        }
        f = {
          type: "stylesheet",
          instance: f,
          count: 1,
          state: g
        }, u.set(i, f);
      }
    }
  }
  function jS(e, t) {
    Un.X(e, t);
    var n = Aa;
    if (n && e) {
      var l = Pl(n).hoistableScripts, u = ja(e), i = l.get(u);
      i || (i = n.querySelector(Uu(u)), i || (e = q({ src: e, async: !0 }, t), (t = qt.get(u)) && vs(e, t), i = n.createElement("script"), Ie(i), ut(i, "link", e), n.head.appendChild(i)), i = {
        type: "script",
        instance: i,
        count: 1,
        state: null
      }, l.set(u, i));
    }
  }
  function US(e, t) {
    Un.M(e, t);
    var n = Aa;
    if (n && e) {
      var l = Pl(n).hoistableScripts, u = ja(e), i = l.get(u);
      i || (i = n.querySelector(Uu(u)), i || (e = q({ src: e, async: !0, type: "module" }, t), (t = qt.get(u)) && vs(e, t), i = n.createElement("script"), Ie(i), ut(i, "link", e), n.head.appendChild(i)), i = {
        type: "script",
        instance: i,
        count: 1,
        state: null
      }, l.set(u, i));
    }
  }
  function Np(e, t, n, l) {
    var u = (u = qn.current) ? Nu(u) : null;
    if (!u) throw Error(c(446));
    switch (e) {
      case "meta":
      case "title":
        return null;
      case "style":
        return typeof n.precedence == "string" && typeof n.href == "string" ? (n = Na(n.href), t = Pl(
          u
        ).hoistableStyles, l = t.get(n), l || (l = {
          type: "style",
          instance: null,
          count: 0,
          state: null
        }, t.set(n, l)), l) : { type: "void", instance: null, count: 0, state: null };
      case "link":
        if (n.rel === "stylesheet" && typeof n.href == "string" && typeof n.precedence == "string") {
          e = Na(n.href);
          var i = Pl(
            u
          ).hoistableStyles, f = i.get(e);
          if (f || (u = u.ownerDocument || u, f = {
            type: "stylesheet",
            instance: null,
            count: 0,
            state: { loading: 0, preload: null }
          }, i.set(e, f), (i = u.querySelector(
            ju(e)
          )) ? i._p || (f.instance = i, f.state.loading = 5) : (i = qt.get(e), i || (i = {
            rel: "preload",
            as: "style",
            href: n.href,
            crossOrigin: n.crossOrigin,
            integrity: n.integrity,
            media: n.media,
            hrefLang: n.hrefLang,
            referrerPolicy: n.referrerPolicy
          }, qt.set(e, i)), HS(
            u,
            e,
            i,
            f.state
          ))), t && l === null)
            throw Error(c(528, ""));
          return f;
        }
        if (t && l !== null)
          throw Error(c(529, ""));
        return null;
      case "script":
        return t = n.async, n = n.src, typeof n == "string" && t && typeof t != "function" && typeof t != "symbol" ? (n = ja(n), t = Pl(
          u
        ).hoistableScripts, l = t.get(n), l || (l = {
          type: "script",
          instance: null,
          count: 0,
          state: null
        }, t.set(n, l)), l) : { type: "void", instance: null, count: 0, state: null };
      default:
        throw Error(c(444, e));
    }
  }
  function Na(e) {
    return 'href="' + Nt(e) + '"';
  }
  function ju(e) {
    return 'link[rel="stylesheet"][' + e + "]";
  }
  function jp(e) {
    return q({}, e, {
      "data-precedence": e.precedence,
      precedence: null
    });
  }
  function HS(e, t, n, l) {
    if (t = e.querySelector(
      'link[rel="preload"][as="style"][' + t + "]"
    )) {
      if (t[ai] !== !0) {
        l.loading = 1;
        return;
      }
    } else
      t = e.createElement("link"), t[ai] = !0, t.onload = t.onerror = Ff.bind(null, t), ut(t, "link", n), Ie(t), e.head.appendChild(t);
    l.preload = t, t.addEventListener("load", function() {
      return l.loading |= 1;
    }), t.addEventListener("error", function() {
      return l.loading |= 2;
    });
  }
  function ja(e) {
    return '[src="' + Nt(e) + '"]';
  }
  function Uu(e) {
    return "script[async]" + e;
  }
  function Up(e, t, n) {
    if (t.count++, t.instance === null)
      switch (t.type) {
        case "style":
          var l = e.querySelector(
            'style[data-href~="' + Nt(n.href) + '"]'
          );
          if (l)
            return t.instance = l, Ie(l), l;
          var u = q({}, n, {
            "data-href": n.href,
            "data-precedence": n.precedence,
            href: null,
            precedence: null
          });
          return l = (e.ownerDocument || e).createElement(
            "style"
          ), Ie(l), ut(l, "style", u), vo(l, n.precedence, e), t.instance = l;
        case "stylesheet":
          u = Na(n.href);
          var i = e.querySelector(
            ju(u)
          );
          if (i)
            return t.state.loading |= 4, t.instance = i, Ie(i), i;
          l = jp(n), (u = qt.get(u)) && ps(l, u), i = (e.ownerDocument || e).createElement("link"), Ie(i);
          var f = i;
          return f._p = new Promise(function(g, y) {
            f.onload = g, f.onerror = y;
          }), ut(i, "link", l), t.state.loading |= 4, vo(i, n.precedence, e), t.instance = i;
        case "script":
          return i = ja(n.src), (u = e.querySelector(
            Uu(i)
          )) ? (t.instance = u, Ie(u), u) : (l = n, (u = qt.get(i)) && (l = q({}, n), vs(l, u)), e = e.ownerDocument || e, u = e.createElement("script"), Ie(u), ut(u, "link", l), e.head.appendChild(u), t.instance = u);
        case "void":
          return null;
        default:
          throw Error(c(443, t.type));
      }
    else
      t.type === "stylesheet" && (t.state.loading & 4) === 0 && (l = t.instance, t.state.loading |= 4, vo(l, n.precedence, e));
    return t.instance;
  }
  function vo(e, t, n) {
    for (var l = n.querySelectorAll(
      'link[rel="stylesheet"][data-precedence],style[data-precedence]'
    ), u = l.length ? l[l.length - 1] : null, i = u, f = 0; f < l.length; f++) {
      var g = l[f];
      if (g.dataset.precedence === t) i = g;
      else if (i !== u) break;
    }
    i ? i.parentNode.insertBefore(e, i.nextSibling) : (t = n.nodeType === 9 ? n.head : n, t.insertBefore(e, t.firstChild));
  }
  function ps(e, t) {
    e.crossOrigin == null && (e.crossOrigin = t.crossOrigin), e.referrerPolicy == null && (e.referrerPolicy = t.referrerPolicy), e.title == null && (e.title = t.title);
  }
  function vs(e, t) {
    e.crossOrigin == null && (e.crossOrigin = t.crossOrigin), e.referrerPolicy == null && (e.referrerPolicy = t.referrerPolicy), e.integrity == null && (e.integrity = t.integrity);
  }
  var ho = null;
  function Hp(e, t, n) {
    if (ho === null) {
      var l = /* @__PURE__ */ new Map(), u = ho = /* @__PURE__ */ new Map();
      u.set(n, l);
    } else
      u = ho, l = u.get(n), l || (l = /* @__PURE__ */ new Map(), u.set(n, l));
    if (l.has(e)) return l;
    for (l.set(e, null), n = n.getElementsByTagName(e), u = 0; u < n.length; u++) {
      var i = n[u];
      if (!(i[Ja] || i[et] || e === "link" && i.getAttribute("rel") === "stylesheet") && i.namespaceURI !== "http://www.w3.org/2000/svg") {
        var f = i.getAttribute(t) || "";
        f = e + f;
        var g = l.get(f);
        g ? g.push(i) : l.set(f, [i]);
      }
    }
    return l;
  }
  function hs(e, t, n) {
    e = e.ownerDocument || e, e.head.insertBefore(
      n,
      t === "title" ? e.querySelector("head > title") : null
    );
  }
  function VS(e, t, n) {
    if (n === 1 || t.itemProp != null) return !1;
    switch (e) {
      case "meta":
      case "title":
        return !0;
      case "style":
        if (typeof t.precedence != "string" || typeof t.href != "string" || t.href === "")
          break;
        return !0;
      case "link":
        if (typeof t.rel != "string" || typeof t.href != "string" || t.href === "" || t.onLoad || t.onError)
          break;
        switch (t.rel) {
          case "stylesheet":
            return e = t.disabled, typeof t.precedence == "string" && e == null;
          default:
            return !0;
        }
      case "script":
        if (t.async && typeof t.async != "function" && typeof t.async != "symbol" && !t.onLoad && !t.onError && t.src && typeof t.src == "string")
          return !0;
    }
    return !1;
  }
  function Vp(e, t) {
    return e === "img" && t.src != null && t.src !== "" && t.onLoad == null && t.loading !== "lazy";
  }
  function Lp(e) {
    return !(e.type === "stylesheet" && (e.state.loading & 3) === 0);
  }
  function Bp(e) {
    return (e.width || 100) * (e.height || 100) * (typeof devicePixelRatio == "number" ? devicePixelRatio : 1) * 0.25;
  }
  function Gp(e, t) {
    typeof t.decode == "function" && (e.imgCount++, t.complete || (e.imgBytes += Bp(t), e.suspenseyImages.push(t)), e = GS.bind(e), t.decode().then(e, e));
  }
  function LS(e, t, n, l) {
    if (n.type === "stylesheet" && (typeof l.media != "string" || matchMedia(l.media).matches !== !1) && (n.state.loading & 4) === 0) {
      if (n.instance === null) {
        var u = Na(l.href), i = t.querySelector(
          ju(u)
        );
        if (i) {
          t = i._p, t !== null && typeof t == "object" && typeof t.then == "function" && (e.count++, e = Hu.bind(e), t.then(e, e)), n.state.loading |= 4, n.instance = i, Ie(i);
          return;
        }
        i = t.ownerDocument || t, l = jp(l), (u = qt.get(u)) && ps(l, u), i = i.createElement("link"), Ie(i);
        var f = i;
        f._p = new Promise(function(g, y) {
          f.onload = g, f.onerror = y;
        }), ut(i, "link", l), n.instance = i;
      }
      e.stylesheets === null && (e.stylesheets = /* @__PURE__ */ new Map()), e.stylesheets.set(n, t), (t = n.state.preload) && (n.state.loading & 3) === 0 && (e.count++, n = Hu.bind(e), t.addEventListener("load", n), t.addEventListener("error", n));
    }
  }
  var yo = 0;
  function BS(e, t) {
    return e.stylesheets && e.count === 0 && _o(e, e.stylesheets), 0 < e.count || 0 < e.imgCount ? function(n) {
      var l = setTimeout(function() {
        if (e.stylesheets && _o(e, e.stylesheets), e.unsuspend) {
          var i = e.unsuspend;
          e.unsuspend = null, i();
        }
      }, 6e4 + t);
      0 < e.imgBytes && yo === 0 && (yo = 62500 * lS());
      var u = setTimeout(
        function() {
          if (e.waitingForImages = !1, e.count === 0 && (e.stylesheets && _o(e, e.stylesheets), e.unsuspend)) {
            var i = e.unsuspend;
            e.unsuspend = null, i();
          }
        },
        (e.imgBytes > yo ? 50 : 800) + t
      );
      return e.unsuspend = n, function() {
        e.unsuspend = null, clearTimeout(l), clearTimeout(u);
      };
    } : null;
  }
  function qp(e) {
    if (e.count === 0 && (e.imgCount === 0 || !e.waitingForImages)) {
      if (e.stylesheets) _o(e, e.stylesheets);
      else if (e.unsuspend) {
        var t = e.unsuspend;
        e.unsuspend = null, t();
      }
    }
  }
  function Hu() {
    this.count--, qp(this);
  }
  function GS() {
    this.imgCount--, qp(this);
  }
  var So = null;
  function _o(e, t) {
    e.stylesheets = null, e.unsuspend !== null && (e.count++, So = /* @__PURE__ */ new Map(), t.forEach(qS, e), So = null, Hu.call(e));
  }
  function qS(e, t) {
    if (!(t.state.loading & 4)) {
      var n = So.get(e);
      if (n) var l = n.get(null);
      else {
        n = /* @__PURE__ */ new Map(), So.set(e, n);
        for (var u = e.querySelectorAll(
          "link[data-precedence],style[data-precedence]"
        ), i = 0; i < u.length; i++) {
          var f = u[i];
          (f.nodeName === "LINK" || f.getAttribute("media") !== "not all") && (n.set(f.dataset.precedence, f), l = f);
        }
        l && n.set(null, l);
      }
      u = t.instance, f = u.getAttribute("data-precedence"), i = n.get(f) || l, i === l && n.set(null, u), n.set(f, u), this.count++, l = Hu.bind(this), u.addEventListener("load", l), u.addEventListener("error", l), i ? i.parentNode.insertBefore(u, i.nextSibling) : (e = e.nodeType === 9 ? e.head : e, e.insertBefore(u, e.firstChild)), t.state.loading |= 4;
    }
  }
  var Ua = {
    $$typeof: qe,
    Provider: null,
    Consumer: null,
    _currentValue: _n,
    _currentValue2: _n,
    _threadCount: 0
  };
  function YS(e, t, n, l, u, i, f, g, y) {
    this.tag = 1, this.containerInfo = e, this.pingCache = this.current = this.pendingChildren = null, this.timeoutHandle = -1, this.callbackNode = this.next = this.pendingContext = this.context = this.cancelPendingCommit = null, this.callbackPriority = 0, this.expirationTimes = Po(-1), this.entangledLanes = this.shellSuspendCounter = this.errorRecoveryDisabledLanes = this.expiredLanes = this.warmLanes = this.pingedLanes = this.suspendedLanes = this.pendingLanes = 0, this.entanglements = Po(0), this.hiddenUpdates = Po(null), this.identifierPrefix = l, this.onUncaughtError = u, this.onCaughtError = i, this.onRecoverableError = f, this.pooledCache = null, this.pooledCacheLanes = 0, this.formState = y, this.transitionTypes = null, this.incompleteTransitions = /* @__PURE__ */ new Map();
  }
  function Yp(e, t, n, l, u, i, f, g, y, D, A, H) {
    return e = new YS(
      e,
      t,
      n,
      f,
      y,
      D,
      A,
      H,
      g
    ), t = 1, i === !0 && (t |= 24), i = mt(3, null, null, t), e.current = i, i.stateNode = e, t = Ar(), t.refCount++, e.pooledCache = t, t.refCount++, i.memoizedState = {
      element: l,
      isDehydrated: n,
      cache: t
    }, Hr(i), e;
  }
  function Xp(e) {
    return e ? (e = oa, e) : oa;
  }
  function Qp(e, t, n, l, u, i) {
    u = Xp(u), l.context === null ? l.context = u : l.pendingContext = u, l = kn(t), l.payload = { element: n }, i = i === void 0 ? null : i, i !== null && (l.callback = i), n = Wn(e, l, t), n !== null && (yt(n, e, t), gu(n, e, t));
  }
  function Fp(e, t) {
    if (e = e.memoizedState, e !== null && e.dehydrated !== null) {
      var n = e.retryLane;
      e.retryLane = n !== 0 && n < t ? n : t;
    }
  }
  function ys(e, t) {
    Fp(e, t), (e = e.alternate) && Fp(e, t);
  }
  function Zp(e) {
    if (e.tag === 13 || e.tag === 31) {
      var t = Tl(e, 67108864);
      t !== null && yt(t, e, 67108864), ys(e, 67108864);
    }
  }
  function Kp(e) {
    if (e.tag === 13 || e.tag === 31) {
      var t = wt();
      t = ko(t);
      var n = Tl(e, t);
      n !== null && yt(n, e, t), ys(e, t);
    }
  }
  var Ha = !0;
  function XS(e, t, n, l) {
    var u = J.T;
    J.T = null;
    var i = oe.p;
    try {
      oe.p = 2, Ss(e, t, n, l);
    } finally {
      oe.p = i, J.T = u;
    }
  }
  function QS(e, t, n, l) {
    var u = J.T;
    J.T = null;
    var i = oe.p;
    try {
      oe.p = 8, Ss(e, t, n, l);
    } finally {
      oe.p = i, J.T = u;
    }
  }
  function Ss(e, t, n, l) {
    if (Ha) {
      var u = _s(l);
      if (u === null)
        es(
          e,
          t,
          l,
          bo,
          n
        ), Ip(e, l);
      else if (ZS(
        u,
        e,
        t,
        n,
        l
      ))
        l.stopPropagation();
      else if (Ip(e, l), t & 4 && -1 < FS.indexOf(e)) {
        for (; u !== null; ) {
          var i = Jl(u);
          if (i !== null)
            switch (i.tag) {
              case 3:
                if (i = i.stateNode, i.current.memoizedState.isDehydrated) {
                  var f = bl(i.pendingLanes);
                  if (f !== 0) {
                    var g = i;
                    for (g.pendingLanes |= 2, g.entangledLanes |= 2; f; ) {
                      var y = 1 << 31 - Ct(f);
                      g.entanglements[1] |= y, f &= ~y;
                    }
                    gn(i), (xe & 6) === 0 && (uo = _t() + 500, wu(0));
                  }
                }
                break;
              case 31:
              case 13:
                g = Tl(i, 2), g !== null && yt(g, i, 2), ro(), ys(i, 2);
            }
          if (i = _s(l), i === null && es(
            e,
            t,
            l,
            bo,
            n
          ), i === u) break;
          u = i;
        }
        u !== null && l.stopPropagation();
      } else
        es(
          e,
          t,
          l,
          null,
          n
        );
    }
  }
  function _s(e) {
    return e = ur(e), bs(e);
  }
  var bo = null;
  function bs(e) {
    if (bo = null, e = Cl(e), e !== null) {
      var t = d(e);
      if (t === null) e = null;
      else {
        var n = t.tag;
        if (n === 13) {
          if (e = m(t), e !== null) return e;
          e = null;
        } else if (n === 31) {
          if (e = p(t), e !== null) return e;
          e = null;
        } else if (n === 3) {
          if (t.stateNode.current.memoizedState.isDehydrated)
            return t.tag === 3 ? t.stateNode.containerInfo : null;
          e = null;
        } else t !== e && (e = null);
      }
    }
    return bo = e, null;
  }
  function $p(e) {
    switch (e) {
      case "beforetoggle":
      case "cancel":
      case "click":
      case "close":
      case "contextmenu":
      case "copy":
      case "cut":
      case "auxclick":
      case "dblclick":
      case "dragend":
      case "dragstart":
      case "drop":
      case "focusin":
      case "focusout":
      case "input":
      case "invalid":
      case "keydown":
      case "keypress":
      case "keyup":
      case "mousedown":
      case "mouseup":
      case "paste":
      case "pause":
      case "play":
      case "pointercancel":
      case "pointerdown":
      case "pointerup":
      case "ratechange":
      case "reset":
      case "seeked":
      case "submit":
      case "toggle":
      case "touchcancel":
      case "touchend":
      case "touchstart":
      case "volumechange":
      case "change":
      case "selectionchange":
      case "textInput":
      case "compositionstart":
      case "compositionend":
      case "compositionupdate":
      case "beforeblur":
      case "afterblur":
      case "beforeinput":
      case "blur":
      case "fullscreenchange":
      case "fullscreenerror":
      case "focus":
      case "hashchange":
      case "popstate":
      case "select":
      case "selectstart":
        return 2;
      case "drag":
      case "dragenter":
      case "dragexit":
      case "dragleave":
      case "dragover":
      case "mousemove":
      case "mouseout":
      case "mouseover":
      case "pointermove":
      case "pointerout":
      case "pointerover":
      case "resize":
      case "scroll":
      case "touchmove":
      case "wheel":
      case "mouseenter":
      case "mouseleave":
      case "pointerenter":
      case "pointerleave":
        return 8;
      case "message":
        switch (l0()) {
          case Nf:
            return 2;
          case jf:
            return 8;
          case Wu:
          case a0:
            return 32;
          case Uf:
            return 268435456;
          default:
            return 32;
        }
      default:
        return 32;
    }
  }
  var Cs = !1, fl = null, dl = null, gl = null, Vu = /* @__PURE__ */ new Map(), Lu = /* @__PURE__ */ new Map(), ml = [], FS = "mousedown mouseup touchcancel touchend touchstart auxclick dblclick pointercancel pointerdown pointerup dragend dragstart drop compositionend compositionstart keydown keypress keyup input textInput copy cut paste click change contextmenu reset".split(
    " "
  );
  function Ip(e, t) {
    switch (e) {
      case "focusin":
      case "focusout":
        fl = null;
        break;
      case "dragenter":
      case "dragleave":
        dl = null;
        break;
      case "mouseover":
      case "mouseout":
        gl = null;
        break;
      case "pointerover":
      case "pointerout":
        Vu.delete(t.pointerId);
        break;
      case "gotpointercapture":
      case "lostpointercapture":
        Lu.delete(t.pointerId);
    }
  }
  function Bu(e, t, n, l, u, i) {
    return e === null || e.nativeEvent !== i ? (e = {
      blockedOn: t,
      domEventName: n,
      eventSystemFlags: l,
      nativeEvent: i,
      targetContainers: [u]
    }, t !== null && (t = Jl(t), t !== null && Zp(t)), e) : (e.eventSystemFlags |= l, t = e.targetContainers, u !== null && t.indexOf(u) === -1 && t.push(u), e);
  }
  function ZS(e, t, n, l, u) {
    switch (t) {
      case "focusin":
        return fl = Bu(
          fl,
          e,
          t,
          n,
          l,
          u
        ), !0;
      case "dragenter":
        return dl = Bu(
          dl,
          e,
          t,
          n,
          l,
          u
        ), !0;
      case "mouseover":
        return gl = Bu(
          gl,
          e,
          t,
          n,
          l,
          u
        ), !0;
      case "pointerover":
        var i = u.pointerId;
        return Vu.set(
          i,
          Bu(
            Vu.get(i) || null,
            e,
            t,
            n,
            l,
            u
          )
        ), !0;
      case "gotpointercapture":
        return i = u.pointerId, Lu.set(
          i,
          Bu(
            Lu.get(i) || null,
            e,
            t,
            n,
            l,
            u
          )
        ), !0;
    }
    return !1;
  }
  function Jp(e) {
    var t = Cl(e.target);
    if (t !== null) {
      var n = d(t);
      if (n !== null) {
        if (t = n.tag, t === 13) {
          if (t = m(n), t !== null) {
            e.blockedOn = t, Yf(e.priority, function() {
              Kp(n);
            });
            return;
          }
        } else if (t === 31) {
          if (t = p(n), t !== null) {
            e.blockedOn = t, Yf(e.priority, function() {
              Kp(n);
            });
            return;
          }
        } else if (t === 3 && n.stateNode.current.memoizedState.isDehydrated) {
          e.blockedOn = n.tag === 3 ? n.stateNode.containerInfo : null;
          return;
        }
      }
    }
    e.blockedOn = null;
  }
  function Co(e) {
    if (e.blockedOn !== null) return !1;
    for (var t = e.targetContainers; 0 < t.length; ) {
      var n = _s(e.nativeEvent);
      if (n === null) {
        n = e.nativeEvent;
        var l = new n.constructor(
          n.type,
          n
        );
        ar = l, n.target.dispatchEvent(l), ar = null;
      } else
        return t = Jl(n), t !== null && Zp(t), e.blockedOn = n, !1;
      t.shift();
    }
    return !0;
  }
  function Pp(e, t, n) {
    Co(e) && n.delete(t);
  }
  function KS() {
    Cs = !1, fl !== null && Co(fl) && (fl = null), dl !== null && Co(dl) && (dl = null), gl !== null && Co(gl) && (gl = null), Vu.forEach(Pp), Lu.forEach(Pp);
  }
  function Eo(e, t) {
    e.blockedOn === t && (e.blockedOn = null, Cs || (Cs = !0, a.unstable_scheduleCallback(
      a.unstable_NormalPriority,
      KS
    )));
  }
  var xo = null;
  function kp(e) {
    xo !== e && (xo = e, a.unstable_scheduleCallback(
      a.unstable_NormalPriority,
      function() {
        xo === e && (xo = null);
        for (var t = 0; t < e.length; t += 3) {
          var n = e[t], l = e[t + 1], u = e[t + 2];
          if (typeof l != "function") {
            if (bs(l || n) === null)
              continue;
            break;
          }
          var i = Jl(n);
          i !== null && (e.splice(t, 3), t -= 3, lc(
            i,
            {
              pending: !0,
              data: u,
              method: n.method,
              action: l
            },
            l,
            u
          ));
        }
      }
    ));
  }
  function Va(e) {
    function t(y) {
      return Eo(y, e);
    }
    fl !== null && Eo(fl, e), dl !== null && Eo(dl, e), gl !== null && Eo(gl, e), Vu.forEach(t), Lu.forEach(t);
    for (var n = 0; n < ml.length; n++) {
      var l = ml[n];
      l.blockedOn === e && (l.blockedOn = null);
    }
    for (; 0 < ml.length && (n = ml[0], n.blockedOn === null); )
      Jp(n), n.blockedOn === null && ml.shift();
    if (n = (e.ownerDocument || e).$$reactFormReplay, n != null)
      for (l = 0; l < n.length; l += 3) {
        var u = n[l], i = n[l + 1], f = u[gt] || null;
        if (typeof i == "function")
          f || kp(n);
        else if (f) {
          var g = null;
          if (i && i.hasAttribute("formAction")) {
            if (u = i, f = i[gt] || null)
              g = f.formAction;
            else if (bs(u) !== null) continue;
          } else g = f.action;
          typeof g == "function" ? n[l + 1] = g : (n.splice(l, 3), l -= 3), kp(n);
        }
      }
  }
  function Wp() {
    function e(i) {
      i.canIntercept && i.info === "react-transition" && i.intercept({
        handler: function() {
          return new Promise(function(f) {
            return u = f;
          });
        },
        focusReset: "manual",
        scroll: "manual"
      });
    }
    function t() {
      u !== null && (u(), u = null), l || setTimeout(n, 20);
    }
    function n() {
      if (!l && !navigation.transition) {
        var i = navigation.currentEntry;
        i && i.url != null && navigation.navigate(i.url, {
          state: i.getState(),
          info: "react-transition",
          history: "replace"
        });
      }
    }
    if (typeof navigation == "object") {
      var l = !1, u = null;
      return navigation.addEventListener("navigate", e), navigation.addEventListener("navigatesuccess", t), navigation.addEventListener("navigateerror", t), setTimeout(n, 100), function() {
        l = !0, navigation.removeEventListener("navigate", e), navigation.removeEventListener("navigatesuccess", t), navigation.removeEventListener("navigateerror", t), u !== null && (u(), u = null);
      };
    }
  }
  function Es(e) {
    this._internalRoot = e;
  }
  Ro.prototype.render = Es.prototype.render = function(e) {
    var t = this._internalRoot;
    if (t === null) throw Error(c(409));
    var n = t.current, l = wt();
    Qp(n, l, e, t, null, null);
  }, Ro.prototype.unmount = Es.prototype.unmount = function() {
    var e = this._internalRoot;
    if (e !== null) {
      this._internalRoot = null;
      var t = e.containerInfo;
      Qp(e.current, 2, null, e, null, null), ro(), t[Il] = null;
    }
  };
  function Ro(e) {
    this._internalRoot = e;
  }
  Ro.prototype.unstable_scheduleHydration = function(e) {
    if (e) {
      var t = qf();
      e = { blockedOn: null, target: e, priority: t };
      for (var n = 0; n < ml.length && t !== 0 && t < ml[n].priority; n++) ;
      ml.splice(n, 0, e), n === 0 && Jp(e);
    }
  };
  var ev = o.version;
  if (ev !== "19.3.1")
    throw Error(
      c(
        527,
        ev,
        "19.3.1"
      )
    );
  oe.findDOMNode = function(e) {
    var t = e._reactInternals;
    if (t === void 0)
      throw typeof e.render == "function" ? Error(c(188)) : (e = Object.keys(e).join(","), Error(c(268, e)));
    return e = S(t), e = e !== null ? b(e) : null, e = e === null ? null : e.stateNode, e;
  };
  var $S = {
    bundleType: 0,
    version: "19.3.1",
    rendererPackageName: "react-dom",
    currentDispatcherRef: J,
    reconcilerVersion: "19.3.1"
  };
  if (typeof __REACT_DEVTOOLS_GLOBAL_HOOK__ < "u") {
    var To = __REACT_DEVTOOLS_GLOBAL_HOOK__;
    if (!To.isDisabled && To.supportsFiber)
      try {
        Ka = To.inject(
          $S
        ), bt = To;
      } catch {
      }
  }
  return qu.createRoot = function(e, t) {
    if (!s(e)) throw Error(c(299));
    var n = !1, l = "", u = Xg, i = Qg, f = Fg;
    return t != null && (t.unstable_strictMode === !0 && (n = !0), t.identifierPrefix !== void 0 && (l = t.identifierPrefix), t.onUncaughtError !== void 0 && (u = t.onUncaughtError), t.onCaughtError !== void 0 && (i = t.onCaughtError), t.onRecoverableError !== void 0 && (f = t.onRecoverableError)), t = Yp(
      e,
      1,
      !1,
      null,
      null,
      n,
      l,
      null,
      u,
      i,
      f,
      Wp
    ), e[Il] = t.current, Wc(e), new Es(t);
  }, qu.hydrateRoot = function(e, t, n) {
    if (!s(e)) throw Error(c(299));
    var l = !1, u = "", i = Xg, f = Qg, g = Fg, y = null;
    return n != null && (n.unstable_strictMode === !0 && (l = !0), n.identifierPrefix !== void 0 && (u = n.identifierPrefix), n.onUncaughtError !== void 0 && (i = n.onUncaughtError), n.onCaughtError !== void 0 && (f = n.onCaughtError), n.onRecoverableError !== void 0 && (g = n.onRecoverableError), n.formState !== void 0 && (y = n.formState)), t = Yp(
      e,
      1,
      !0,
      t,
      n ?? null,
      l,
      u,
      y,
      i,
      f,
      g,
      Wp
    ), t.context = Xp(null), n = t.current, l = wt(), l = ko(l), u = kn(l), u.callback = null, Wn(n, u, l), n = l, t.current.lanes = n, Ia(t, n), gn(t), e[Il] = t.current, Wc(e), new Ro(t);
  }, qu.version = "19.3.1", qu;
}
var sv;
function u1() {
  if (sv) return Rs.exports;
  sv = 1;
  function a() {
    if (!(typeof __REACT_DEVTOOLS_GLOBAL_HOOK__ > "u" || typeof __REACT_DEVTOOLS_GLOBAL_HOOK__.checkDCE != "function"))
      try {
        __REACT_DEVTOOLS_GLOBAL_HOOK__.checkDCE(a);
      } catch (o) {
        console.error(o);
      }
  }
  return a(), Rs.exports = a1(), Rs.exports;
}
var i1 = u1(), w = gf();
const Hv = /* @__PURE__ */ PS(w), Fl = /* @__PURE__ */ JS({
  __proto__: null,
  default: Hv
}, [w]);
/**
   * table-core
   *
   * Copyright (c) TanStack
   *
   * This source code is licensed under the MIT license found in the
   * LICENSE.md file in the root directory of this source tree.
   *
   * @license MIT
   */
function vl(a, o) {
  return typeof a == "function" ? a(o) : a;
}
function Mt(a, o) {
  return (r) => {
    o.setState((c) => ({
      ...c,
      [a]: vl(r, c[a])
    }));
  };
}
function Lo(a) {
  return a instanceof Function;
}
function o1(a) {
  return Array.isArray(a) && a.every((o) => typeof o == "number");
}
function r1(a, o) {
  const r = [], c = (s) => {
    s.forEach((d) => {
      r.push(d);
      const m = o(d);
      m != null && m.length && c(m);
    });
  };
  return c(a), r;
}
function ue(a, o, r) {
  let c = [], s;
  return (d) => {
    let m;
    r.key && r.debug && (m = Date.now());
    const p = a(d);
    if (!(p.length !== c.length || p.some((b, h) => c[h] !== b)))
      return s;
    c = p;
    let S;
    if (r.key && r.debug && (S = Date.now()), s = o(...p), r == null || r.onChange == null || r.onChange(s), r.key && r.debug && r != null && r.debug()) {
      const b = Math.round((Date.now() - m) * 100) / 100, h = Math.round((Date.now() - S) * 100) / 100, _ = h / 16, O = (N, j) => {
        for (N = String(N); N.length < j; )
          N = " " + N;
        return N;
      };
      console.info(`%c⏱ ${O(h, 5)} /${O(b, 5)} ms`, `
            font-size: .6rem;
            font-weight: bold;
            color: hsl(${Math.max(0, Math.min(120 - 120 * _, 120))}deg 100% 31%);`, r == null ? void 0 : r.key);
    }
    return s;
  };
}
function ie(a, o, r, c) {
  return {
    debug: () => {
      var s;
      return (s = a == null ? void 0 : a.debugAll) != null ? s : a[o];
    },
    key: !1,
    onChange: c
  };
}
function c1(a, o, r, c) {
  const s = () => {
    var m;
    return (m = d.getValue()) != null ? m : a.options.renderFallbackValue;
  }, d = {
    id: `${o.id}_${r.id}`,
    row: o,
    column: r,
    getValue: () => o.getValue(c),
    renderValue: s,
    getContext: ue(() => [a, r, o, d], (m, p, v, S) => ({
      table: m,
      column: p,
      row: v,
      cell: S,
      getValue: S.getValue,
      renderValue: S.renderValue
    }), ie(a.options, "debugCells"))
  };
  return a._features.forEach((m) => {
    m.createCell == null || m.createCell(d, r, o, a);
  }, {}), d;
}
function s1(a, o, r, c) {
  var s, d;
  const p = {
    ...a._getDefaultColumnDef(),
    ...o
  }, v = p.accessorKey;
  let S = (s = (d = p.id) != null ? d : v ? typeof String.prototype.replaceAll == "function" ? v.replaceAll(".", "_") : v.replace(/\./g, "_") : void 0) != null ? s : typeof p.header == "string" ? p.header : void 0, b;
  if (p.accessorFn ? b = p.accessorFn : v && (v.includes(".") ? b = (_) => {
    let O = _;
    for (const j of v.split(".")) {
      var N;
      O = (N = O) == null ? void 0 : N[j];
    }
    return O;
  } : b = (_) => _[p.accessorKey]), !S)
    throw new Error();
  let h = {
    id: `${String(S)}`,
    accessorFn: b,
    parent: c,
    depth: r,
    columnDef: p,
    columns: [],
    getFlatColumns: ue(() => [!0], () => {
      var _;
      return [h, ...(_ = h.columns) == null ? void 0 : _.flatMap((O) => O.getFlatColumns())];
    }, ie(a.options, "debugColumns")),
    getLeafColumns: ue(() => [a._getOrderColumnsFn()], (_) => {
      var O;
      if ((O = h.columns) != null && O.length) {
        let N = h.columns.flatMap((j) => j.getLeafColumns());
        return _(N);
      }
      return [h];
    }, ie(a.options, "debugColumns"))
  };
  for (const _ of a._features)
    _.createColumn == null || _.createColumn(h, a);
  return h;
}
const rt = "debugHeaders";
function fv(a, o, r) {
  var c;
  let d = {
    id: (c = r.id) != null ? c : o.id,
    column: o,
    index: r.index,
    isPlaceholder: !!r.isPlaceholder,
    placeholderId: r.placeholderId,
    depth: r.depth,
    subHeaders: [],
    colSpan: 0,
    rowSpan: 0,
    headerGroup: null,
    getLeafHeaders: () => {
      const m = [], p = (v) => {
        v.subHeaders && v.subHeaders.length && v.subHeaders.map(p), m.push(v);
      };
      return p(d), m;
    },
    getContext: () => ({
      table: a,
      header: d,
      column: o
    })
  };
  return a._features.forEach((m) => {
    m.createHeader == null || m.createHeader(d, a);
  }), d;
}
const f1 = {
  createTable: (a) => {
    a.getHeaderGroups = ue(() => [a.getAllColumns(), a.getVisibleLeafColumns(), a.getState().columnPinning.left, a.getState().columnPinning.right], (o, r, c, s) => {
      var d, m;
      const p = (d = c == null ? void 0 : c.map((h) => r.find((_) => _.id === h)).filter(Boolean)) != null ? d : [], v = (m = s == null ? void 0 : s.map((h) => r.find((_) => _.id === h)).filter(Boolean)) != null ? m : [], S = r.filter((h) => !(c != null && c.includes(h.id)) && !(s != null && s.includes(h.id)));
      return Do(o, [...p, ...S, ...v], a);
    }, ie(a.options, rt)), a.getCenterHeaderGroups = ue(() => [a.getAllColumns(), a.getVisibleLeafColumns(), a.getState().columnPinning.left, a.getState().columnPinning.right], (o, r, c, s) => (r = r.filter((d) => !(c != null && c.includes(d.id)) && !(s != null && s.includes(d.id))), Do(o, r, a, "center")), ie(a.options, rt)), a.getLeftHeaderGroups = ue(() => [a.getAllColumns(), a.getVisibleLeafColumns(), a.getState().columnPinning.left], (o, r, c) => {
      var s;
      const d = (s = c == null ? void 0 : c.map((m) => r.find((p) => p.id === m)).filter(Boolean)) != null ? s : [];
      return Do(o, d, a, "left");
    }, ie(a.options, rt)), a.getRightHeaderGroups = ue(() => [a.getAllColumns(), a.getVisibleLeafColumns(), a.getState().columnPinning.right], (o, r, c) => {
      var s;
      const d = (s = c == null ? void 0 : c.map((m) => r.find((p) => p.id === m)).filter(Boolean)) != null ? s : [];
      return Do(o, d, a, "right");
    }, ie(a.options, rt)), a.getFooterGroups = ue(() => [a.getHeaderGroups()], (o) => [...o].reverse(), ie(a.options, rt)), a.getLeftFooterGroups = ue(() => [a.getLeftHeaderGroups()], (o) => [...o].reverse(), ie(a.options, rt)), a.getCenterFooterGroups = ue(() => [a.getCenterHeaderGroups()], (o) => [...o].reverse(), ie(a.options, rt)), a.getRightFooterGroups = ue(() => [a.getRightHeaderGroups()], (o) => [...o].reverse(), ie(a.options, rt)), a.getFlatHeaders = ue(() => [a.getHeaderGroups()], (o) => o.map((r) => r.headers).flat(), ie(a.options, rt)), a.getLeftFlatHeaders = ue(() => [a.getLeftHeaderGroups()], (o) => o.map((r) => r.headers).flat(), ie(a.options, rt)), a.getCenterFlatHeaders = ue(() => [a.getCenterHeaderGroups()], (o) => o.map((r) => r.headers).flat(), ie(a.options, rt)), a.getRightFlatHeaders = ue(() => [a.getRightHeaderGroups()], (o) => o.map((r) => r.headers).flat(), ie(a.options, rt)), a.getCenterLeafHeaders = ue(() => [a.getCenterFlatHeaders()], (o) => o.filter((r) => {
      var c;
      return !((c = r.subHeaders) != null && c.length);
    }), ie(a.options, rt)), a.getLeftLeafHeaders = ue(() => [a.getLeftFlatHeaders()], (o) => o.filter((r) => {
      var c;
      return !((c = r.subHeaders) != null && c.length);
    }), ie(a.options, rt)), a.getRightLeafHeaders = ue(() => [a.getRightFlatHeaders()], (o) => o.filter((r) => {
      var c;
      return !((c = r.subHeaders) != null && c.length);
    }), ie(a.options, rt)), a.getLeafHeaders = ue(() => [a.getLeftHeaderGroups(), a.getCenterHeaderGroups(), a.getRightHeaderGroups()], (o, r, c) => {
      var s, d, m, p, v, S;
      return [...(s = (d = o[0]) == null ? void 0 : d.headers) != null ? s : [], ...(m = (p = r[0]) == null ? void 0 : p.headers) != null ? m : [], ...(v = (S = c[0]) == null ? void 0 : S.headers) != null ? v : []].map((b) => b.getLeafHeaders()).flat();
    }, ie(a.options, rt));
  }
};
function Do(a, o, r, c) {
  var s, d;
  let m = 0;
  const p = function(_, O) {
    O === void 0 && (O = 1), m = Math.max(m, O), _.filter((N) => N.getIsVisible()).forEach((N) => {
      var j;
      (j = N.columns) != null && j.length && p(N.columns, O + 1);
    }, 0);
  };
  p(a);
  let v = [];
  const S = (_, O) => {
    const N = {
      depth: O,
      id: [c, `${O}`].filter(Boolean).join("_"),
      headers: []
    }, j = [];
    _.forEach((L) => {
      const B = [...j].reverse()[0], $ = L.column.depth === N.depth;
      let Q, te = !1;
      if ($ && L.column.parent ? Q = L.column.parent : (Q = L.column, te = !0), B && (B == null ? void 0 : B.column) === Q)
        B.subHeaders.push(L);
      else {
        const V = fv(r, Q, {
          id: [c, O, Q.id, L == null ? void 0 : L.id].filter(Boolean).join("_"),
          isPlaceholder: te,
          placeholderId: te ? `${j.filter((X) => X.column === Q).length}` : void 0,
          depth: O,
          index: j.length
        });
        V.subHeaders.push(L), j.push(V);
      }
      N.headers.push(L), L.headerGroup = N;
    }), v.push(N), O > 0 && S(j, O - 1);
  }, b = o.map((_, O) => fv(r, _, {
    depth: m,
    index: O
  }));
  S(b, m - 1), v.reverse();
  const h = (_) => _.filter((N) => N.column.getIsVisible()).map((N) => {
    let j = 0, L = 0, B = [0];
    N.subHeaders && N.subHeaders.length ? (B = [], h(N.subHeaders).forEach((Q) => {
      let {
        colSpan: te,
        rowSpan: V
      } = Q;
      j += te, B.push(V);
    })) : j = 1;
    const $ = Math.min(...B);
    return L = L + $, N.colSpan = j, N.rowSpan = L, {
      colSpan: j,
      rowSpan: L
    };
  });
  return h((s = (d = v[0]) == null ? void 0 : d.headers) != null ? s : []), v;
}
const d1 = (a, o, r, c, s, d, m) => {
  let p = {
    id: o,
    index: c,
    original: r,
    depth: s,
    parentId: m,
    _valuesCache: {},
    _uniqueValuesCache: {},
    getValue: (v) => {
      if (p._valuesCache.hasOwnProperty(v))
        return p._valuesCache[v];
      const S = a.getColumn(v);
      if (S != null && S.accessorFn)
        return p._valuesCache[v] = S.accessorFn(p.original, c), p._valuesCache[v];
    },
    getUniqueValues: (v) => {
      if (p._uniqueValuesCache.hasOwnProperty(v))
        return p._uniqueValuesCache[v];
      const S = a.getColumn(v);
      if (S != null && S.accessorFn)
        return S.columnDef.getUniqueValues ? (p._uniqueValuesCache[v] = S.columnDef.getUniqueValues(p.original, c), p._uniqueValuesCache[v]) : (p._uniqueValuesCache[v] = [p.getValue(v)], p._uniqueValuesCache[v]);
    },
    renderValue: (v) => {
      var S;
      return (S = p.getValue(v)) != null ? S : a.options.renderFallbackValue;
    },
    subRows: [],
    getLeafRows: () => r1(p.subRows, (v) => v.subRows),
    getParentRow: () => p.parentId ? a.getRow(p.parentId, !0) : void 0,
    getParentRows: () => {
      let v = [], S = p;
      for (; ; ) {
        const b = S.getParentRow();
        if (!b) break;
        v.push(b), S = b;
      }
      return v.reverse();
    },
    getAllCells: ue(() => [a.getAllLeafColumns()], (v) => v.map((S) => c1(a, p, S, S.id)), ie(a.options, "debugRows")),
    _getAllCellsByColumnId: ue(() => [p.getAllCells()], (v) => v.reduce((S, b) => (S[b.column.id] = b, S), {}), ie(a.options, "debugRows"))
  };
  for (let v = 0; v < a._features.length; v++) {
    const S = a._features[v];
    S == null || S.createRow == null || S.createRow(p, a);
  }
  return p;
}, g1 = {
  createColumn: (a, o) => {
    a._getFacetedRowModel = o.options.getFacetedRowModel && o.options.getFacetedRowModel(o, a.id), a.getFacetedRowModel = () => a._getFacetedRowModel ? a._getFacetedRowModel() : o.getPreFilteredRowModel(), a._getFacetedUniqueValues = o.options.getFacetedUniqueValues && o.options.getFacetedUniqueValues(o, a.id), a.getFacetedUniqueValues = () => a._getFacetedUniqueValues ? a._getFacetedUniqueValues() : /* @__PURE__ */ new Map(), a._getFacetedMinMaxValues = o.options.getFacetedMinMaxValues && o.options.getFacetedMinMaxValues(o, a.id), a.getFacetedMinMaxValues = () => {
      if (a._getFacetedMinMaxValues)
        return a._getFacetedMinMaxValues();
    };
  }
}, Vv = (a, o, r) => {
  var c, s;
  const d = r == null || (c = r.toString()) == null ? void 0 : c.toLowerCase();
  return !!(!((s = a.getValue(o)) == null || (s = s.toString()) == null || (s = s.toLowerCase()) == null) && s.includes(d));
};
Vv.autoRemove = (a) => Pt(a);
const Lv = (a, o, r) => {
  var c;
  return !!(!((c = a.getValue(o)) == null || (c = c.toString()) == null) && c.includes(r));
};
Lv.autoRemove = (a) => Pt(a);
const Bv = (a, o, r) => {
  var c;
  return ((c = a.getValue(o)) == null || (c = c.toString()) == null ? void 0 : c.toLowerCase()) === (r == null ? void 0 : r.toLowerCase());
};
Bv.autoRemove = (a) => Pt(a);
const Gv = (a, o, r) => {
  var c;
  return (c = a.getValue(o)) == null ? void 0 : c.includes(r);
};
Gv.autoRemove = (a) => Pt(a);
const qv = (a, o, r) => !r.some((c) => {
  var s;
  return !((s = a.getValue(o)) != null && s.includes(c));
});
qv.autoRemove = (a) => Pt(a) || !(a != null && a.length);
const Yv = (a, o, r) => r.some((c) => {
  var s;
  return (s = a.getValue(o)) == null ? void 0 : s.includes(c);
});
Yv.autoRemove = (a) => Pt(a) || !(a != null && a.length);
const Xv = (a, o, r) => a.getValue(o) === r;
Xv.autoRemove = (a) => Pt(a);
const Qv = (a, o, r) => a.getValue(o) == r;
Qv.autoRemove = (a) => Pt(a);
const mf = (a, o, r) => {
  let [c, s] = r;
  const d = a.getValue(o);
  return d >= c && d <= s;
};
mf.resolveFilterValue = (a) => {
  let [o, r] = a, c = typeof o != "number" ? parseFloat(o) : o, s = typeof r != "number" ? parseFloat(r) : r, d = o === null || Number.isNaN(c) ? -1 / 0 : c, m = r === null || Number.isNaN(s) ? 1 / 0 : s;
  if (d > m) {
    const p = d;
    d = m, m = p;
  }
  return [d, m];
};
mf.autoRemove = (a) => Pt(a) || Pt(a[0]) && Pt(a[1]);
const Hn = {
  includesString: Vv,
  includesStringSensitive: Lv,
  equalsString: Bv,
  arrIncludes: Gv,
  arrIncludesAll: qv,
  arrIncludesSome: Yv,
  equals: Xv,
  weakEquals: Qv,
  inNumberRange: mf
};
function Pt(a) {
  return a == null || a === "";
}
const m1 = {
  getDefaultColumnDef: () => ({
    filterFn: "auto"
  }),
  getInitialState: (a) => ({
    columnFilters: [],
    ...a
  }),
  getDefaultOptions: (a) => ({
    onColumnFiltersChange: Mt("columnFilters", a),
    filterFromLeafRows: !1,
    maxLeafRowFilterDepth: 100
  }),
  createColumn: (a, o) => {
    a.getAutoFilterFn = () => {
      const r = o.getCoreRowModel().flatRows[0], c = r == null ? void 0 : r.getValue(a.id);
      return typeof c == "string" ? Hn.includesString : typeof c == "number" ? Hn.inNumberRange : typeof c == "boolean" || c !== null && typeof c == "object" ? Hn.equals : Array.isArray(c) ? Hn.arrIncludes : Hn.weakEquals;
    }, a.getFilterFn = () => {
      var r, c;
      return Lo(a.columnDef.filterFn) ? a.columnDef.filterFn : a.columnDef.filterFn === "auto" ? a.getAutoFilterFn() : (
        // @ts-ignore
        (r = (c = o.options.filterFns) == null ? void 0 : c[a.columnDef.filterFn]) != null ? r : Hn[a.columnDef.filterFn]
      );
    }, a.getCanFilter = () => {
      var r, c, s;
      return ((r = a.columnDef.enableColumnFilter) != null ? r : !0) && ((c = o.options.enableColumnFilters) != null ? c : !0) && ((s = o.options.enableFilters) != null ? s : !0) && !!a.accessorFn;
    }, a.getIsFiltered = () => a.getFilterIndex() > -1, a.getFilterValue = () => {
      var r;
      return (r = o.getState().columnFilters) == null || (r = r.find((c) => c.id === a.id)) == null ? void 0 : r.value;
    }, a.getFilterIndex = () => {
      var r, c;
      return (r = (c = o.getState().columnFilters) == null ? void 0 : c.findIndex((s) => s.id === a.id)) != null ? r : -1;
    }, a.setFilterValue = (r) => {
      o.setColumnFilters((c) => {
        const s = a.getFilterFn(), d = c == null ? void 0 : c.find((b) => b.id === a.id), m = vl(r, d ? d.value : void 0);
        if (dv(s, m, a)) {
          var p;
          return (p = c == null ? void 0 : c.filter((b) => b.id !== a.id)) != null ? p : [];
        }
        const v = {
          id: a.id,
          value: m
        };
        if (d) {
          var S;
          return (S = c == null ? void 0 : c.map((b) => b.id === a.id ? v : b)) != null ? S : [];
        }
        return c != null && c.length ? [...c, v] : [v];
      });
    };
  },
  createRow: (a, o) => {
    a.columnFilters = {}, a.columnFiltersMeta = {};
  },
  createTable: (a) => {
    a.setColumnFilters = (o) => {
      const r = a.getAllLeafColumns(), c = (s) => {
        var d;
        return (d = vl(o, s)) == null ? void 0 : d.filter((m) => {
          const p = r.find((v) => v.id === m.id);
          if (p) {
            const v = p.getFilterFn();
            if (dv(v, m.value, p))
              return !1;
          }
          return !0;
        });
      };
      a.options.onColumnFiltersChange == null || a.options.onColumnFiltersChange(c);
    }, a.resetColumnFilters = (o) => {
      var r, c;
      a.setColumnFilters(o ? [] : (r = (c = a.initialState) == null ? void 0 : c.columnFilters) != null ? r : []);
    }, a.getPreFilteredRowModel = () => a.getCoreRowModel(), a.getFilteredRowModel = () => (!a._getFilteredRowModel && a.options.getFilteredRowModel && (a._getFilteredRowModel = a.options.getFilteredRowModel(a)), a.options.manualFiltering || !a._getFilteredRowModel ? a.getPreFilteredRowModel() : a._getFilteredRowModel());
  }
};
function dv(a, o, r) {
  return (a && a.autoRemove ? a.autoRemove(o, r) : !1) || typeof o > "u" || typeof o == "string" && !o;
}
const p1 = (a, o, r) => r.reduce((c, s) => {
  const d = s.getValue(a);
  return c + (typeof d == "number" ? d : 0);
}, 0), v1 = (a, o, r) => {
  let c;
  return r.forEach((s) => {
    const d = s.getValue(a);
    d != null && (c > d || c === void 0 && d >= d) && (c = d);
  }), c;
}, h1 = (a, o, r) => {
  let c;
  return r.forEach((s) => {
    const d = s.getValue(a);
    d != null && (c < d || c === void 0 && d >= d) && (c = d);
  }), c;
}, y1 = (a, o, r) => {
  let c, s;
  return r.forEach((d) => {
    const m = d.getValue(a);
    m != null && (c === void 0 ? m >= m && (c = s = m) : (c > m && (c = m), s < m && (s = m)));
  }), [c, s];
}, S1 = (a, o) => {
  let r = 0, c = 0;
  if (o.forEach((s) => {
    let d = s.getValue(a);
    d != null && (d = +d) >= d && (++r, c += d);
  }), r) return c / r;
}, _1 = (a, o) => {
  if (!o.length)
    return;
  const r = o.map((d) => d.getValue(a));
  if (!o1(r))
    return;
  if (r.length === 1)
    return r[0];
  const c = Math.floor(r.length / 2), s = r.sort((d, m) => d - m);
  return r.length % 2 !== 0 ? s[c] : (s[c - 1] + s[c]) / 2;
}, b1 = (a, o) => Array.from(new Set(o.map((r) => r.getValue(a))).values()), C1 = (a, o) => new Set(o.map((r) => r.getValue(a))).size, E1 = (a, o) => o.length, zs = {
  sum: p1,
  min: v1,
  max: h1,
  extent: y1,
  mean: S1,
  median: _1,
  unique: b1,
  uniqueCount: C1,
  count: E1
}, x1 = {
  getDefaultColumnDef: () => ({
    aggregatedCell: (a) => {
      var o, r;
      return (o = (r = a.getValue()) == null || r.toString == null ? void 0 : r.toString()) != null ? o : null;
    },
    aggregationFn: "auto"
  }),
  getInitialState: (a) => ({
    grouping: [],
    ...a
  }),
  getDefaultOptions: (a) => ({
    onGroupingChange: Mt("grouping", a),
    groupedColumnMode: "reorder"
  }),
  createColumn: (a, o) => {
    a.toggleGrouping = () => {
      o.setGrouping((r) => r != null && r.includes(a.id) ? r.filter((c) => c !== a.id) : [...r ?? [], a.id]);
    }, a.getCanGroup = () => {
      var r, c;
      return ((r = a.columnDef.enableGrouping) != null ? r : !0) && ((c = o.options.enableGrouping) != null ? c : !0) && (!!a.accessorFn || !!a.columnDef.getGroupingValue);
    }, a.getIsGrouped = () => {
      var r;
      return (r = o.getState().grouping) == null ? void 0 : r.includes(a.id);
    }, a.getGroupedIndex = () => {
      var r;
      return (r = o.getState().grouping) == null ? void 0 : r.indexOf(a.id);
    }, a.getToggleGroupingHandler = () => {
      const r = a.getCanGroup();
      return () => {
        r && a.toggleGrouping();
      };
    }, a.getAutoAggregationFn = () => {
      const r = o.getCoreRowModel().flatRows[0], c = r == null ? void 0 : r.getValue(a.id);
      if (typeof c == "number")
        return zs.sum;
      if (Object.prototype.toString.call(c) === "[object Date]")
        return zs.extent;
    }, a.getAggregationFn = () => {
      var r, c;
      if (!a)
        throw new Error();
      return Lo(a.columnDef.aggregationFn) ? a.columnDef.aggregationFn : a.columnDef.aggregationFn === "auto" ? a.getAutoAggregationFn() : (r = (c = o.options.aggregationFns) == null ? void 0 : c[a.columnDef.aggregationFn]) != null ? r : zs[a.columnDef.aggregationFn];
    };
  },
  createTable: (a) => {
    a.setGrouping = (o) => a.options.onGroupingChange == null ? void 0 : a.options.onGroupingChange(o), a.resetGrouping = (o) => {
      var r, c;
      a.setGrouping(o ? [] : (r = (c = a.initialState) == null ? void 0 : c.grouping) != null ? r : []);
    }, a.getPreGroupedRowModel = () => a.getFilteredRowModel(), a.getGroupedRowModel = () => (!a._getGroupedRowModel && a.options.getGroupedRowModel && (a._getGroupedRowModel = a.options.getGroupedRowModel(a)), a.options.manualGrouping || !a._getGroupedRowModel ? a.getPreGroupedRowModel() : a._getGroupedRowModel());
  },
  createRow: (a, o) => {
    a.getIsGrouped = () => !!a.groupingColumnId, a.getGroupingValue = (r) => {
      if (a._groupingValuesCache.hasOwnProperty(r))
        return a._groupingValuesCache[r];
      const c = o.getColumn(r);
      return c != null && c.columnDef.getGroupingValue ? (a._groupingValuesCache[r] = c.columnDef.getGroupingValue(a.original), a._groupingValuesCache[r]) : a.getValue(r);
    }, a._groupingValuesCache = {};
  },
  createCell: (a, o, r, c) => {
    a.getIsGrouped = () => o.getIsGrouped() && o.id === r.groupingColumnId, a.getIsPlaceholder = () => !a.getIsGrouped() && o.getIsGrouped(), a.getIsAggregated = () => {
      var s;
      return !a.getIsGrouped() && !a.getIsPlaceholder() && !!((s = r.subRows) != null && s.length);
    };
  }
};
function R1(a, o, r) {
  if (!(o != null && o.length) || !r)
    return a;
  const c = a.filter((d) => !o.includes(d.id));
  return r === "remove" ? c : [...o.map((d) => a.find((m) => m.id === d)).filter(Boolean), ...c];
}
const T1 = {
  getInitialState: (a) => ({
    columnOrder: [],
    ...a
  }),
  getDefaultOptions: (a) => ({
    onColumnOrderChange: Mt("columnOrder", a)
  }),
  createColumn: (a, o) => {
    a.getIndex = ue((r) => [Fu(o, r)], (r) => r.findIndex((c) => c.id === a.id), ie(o.options, "debugColumns")), a.getIsFirstColumn = (r) => {
      var c;
      return ((c = Fu(o, r)[0]) == null ? void 0 : c.id) === a.id;
    }, a.getIsLastColumn = (r) => {
      var c;
      const s = Fu(o, r);
      return ((c = s[s.length - 1]) == null ? void 0 : c.id) === a.id;
    };
  },
  createTable: (a) => {
    a.setColumnOrder = (o) => a.options.onColumnOrderChange == null ? void 0 : a.options.onColumnOrderChange(o), a.resetColumnOrder = (o) => {
      var r;
      a.setColumnOrder(o ? [] : (r = a.initialState.columnOrder) != null ? r : []);
    }, a._getOrderColumnsFn = ue(() => [a.getState().columnOrder, a.getState().grouping, a.options.groupedColumnMode], (o, r, c) => (s) => {
      let d = [];
      if (!(o != null && o.length))
        d = s;
      else {
        const m = [...o], p = [...s];
        for (; p.length && m.length; ) {
          const v = m.shift(), S = p.findIndex((b) => b.id === v);
          S > -1 && d.push(p.splice(S, 1)[0]);
        }
        d = [...d, ...p];
      }
      return R1(d, r, c);
    }, ie(a.options, "debugTable"));
  }
}, Ms = () => ({
  left: [],
  right: []
}), D1 = {
  getInitialState: (a) => ({
    columnPinning: Ms(),
    ...a
  }),
  getDefaultOptions: (a) => ({
    onColumnPinningChange: Mt("columnPinning", a)
  }),
  createColumn: (a, o) => {
    a.pin = (r) => {
      const c = a.getLeafColumns().map((s) => s.id).filter(Boolean);
      o.setColumnPinning((s) => {
        var d, m;
        if (r === "right") {
          var p, v;
          return {
            left: ((p = s == null ? void 0 : s.left) != null ? p : []).filter((h) => !(c != null && c.includes(h))),
            right: [...((v = s == null ? void 0 : s.right) != null ? v : []).filter((h) => !(c != null && c.includes(h))), ...c]
          };
        }
        if (r === "left") {
          var S, b;
          return {
            left: [...((S = s == null ? void 0 : s.left) != null ? S : []).filter((h) => !(c != null && c.includes(h))), ...c],
            right: ((b = s == null ? void 0 : s.right) != null ? b : []).filter((h) => !(c != null && c.includes(h)))
          };
        }
        return {
          left: ((d = s == null ? void 0 : s.left) != null ? d : []).filter((h) => !(c != null && c.includes(h))),
          right: ((m = s == null ? void 0 : s.right) != null ? m : []).filter((h) => !(c != null && c.includes(h)))
        };
      });
    }, a.getCanPin = () => a.getLeafColumns().some((c) => {
      var s, d, m;
      return ((s = c.columnDef.enablePinning) != null ? s : !0) && ((d = (m = o.options.enableColumnPinning) != null ? m : o.options.enablePinning) != null ? d : !0);
    }), a.getIsPinned = () => {
      const r = a.getLeafColumns().map((p) => p.id), {
        left: c,
        right: s
      } = o.getState().columnPinning, d = r.some((p) => c == null ? void 0 : c.includes(p)), m = r.some((p) => s == null ? void 0 : s.includes(p));
      return d ? "left" : m ? "right" : !1;
    }, a.getPinnedIndex = () => {
      var r, c;
      const s = a.getIsPinned();
      return s ? (r = (c = o.getState().columnPinning) == null || (c = c[s]) == null ? void 0 : c.indexOf(a.id)) != null ? r : -1 : 0;
    };
  },
  createRow: (a, o) => {
    a.getCenterVisibleCells = ue(() => [a._getAllVisibleCells(), o.getState().columnPinning.left, o.getState().columnPinning.right], (r, c, s) => {
      const d = [...c ?? [], ...s ?? []];
      return r.filter((m) => !d.includes(m.column.id));
    }, ie(o.options, "debugRows")), a.getLeftVisibleCells = ue(() => [a._getAllVisibleCells(), o.getState().columnPinning.left], (r, c) => (c ?? []).map((d) => r.find((m) => m.column.id === d)).filter(Boolean).map((d) => ({
      ...d,
      position: "left"
    })), ie(o.options, "debugRows")), a.getRightVisibleCells = ue(() => [a._getAllVisibleCells(), o.getState().columnPinning.right], (r, c) => (c ?? []).map((d) => r.find((m) => m.column.id === d)).filter(Boolean).map((d) => ({
      ...d,
      position: "right"
    })), ie(o.options, "debugRows"));
  },
  createTable: (a) => {
    a.setColumnPinning = (o) => a.options.onColumnPinningChange == null ? void 0 : a.options.onColumnPinningChange(o), a.resetColumnPinning = (o) => {
      var r, c;
      return a.setColumnPinning(o ? Ms() : (r = (c = a.initialState) == null ? void 0 : c.columnPinning) != null ? r : Ms());
    }, a.getIsSomeColumnsPinned = (o) => {
      var r;
      const c = a.getState().columnPinning;
      if (!o) {
        var s, d;
        return !!((s = c.left) != null && s.length || (d = c.right) != null && d.length);
      }
      return !!((r = c[o]) != null && r.length);
    }, a.getLeftLeafColumns = ue(() => [a.getAllLeafColumns(), a.getState().columnPinning.left], (o, r) => (r ?? []).map((c) => o.find((s) => s.id === c)).filter(Boolean), ie(a.options, "debugColumns")), a.getRightLeafColumns = ue(() => [a.getAllLeafColumns(), a.getState().columnPinning.right], (o, r) => (r ?? []).map((c) => o.find((s) => s.id === c)).filter(Boolean), ie(a.options, "debugColumns")), a.getCenterLeafColumns = ue(() => [a.getAllLeafColumns(), a.getState().columnPinning.left, a.getState().columnPinning.right], (o, r, c) => {
      const s = [...r ?? [], ...c ?? []];
      return o.filter((d) => !s.includes(d.id));
    }, ie(a.options, "debugColumns"));
  }
};
function O1(a) {
  return a || (typeof document < "u" ? document : null);
}
const Oo = {
  size: 150,
  minSize: 20,
  maxSize: Number.MAX_SAFE_INTEGER
}, As = () => ({
  startOffset: null,
  startSize: null,
  deltaOffset: null,
  deltaPercentage: null,
  isResizingColumn: !1,
  columnSizingStart: []
}), w1 = {
  getDefaultColumnDef: () => Oo,
  getInitialState: (a) => ({
    columnSizing: {},
    columnSizingInfo: As(),
    ...a
  }),
  getDefaultOptions: (a) => ({
    columnResizeMode: "onEnd",
    columnResizeDirection: "ltr",
    onColumnSizingChange: Mt("columnSizing", a),
    onColumnSizingInfoChange: Mt("columnSizingInfo", a)
  }),
  createColumn: (a, o) => {
    a.getSize = () => {
      var r, c, s;
      const d = o.getState().columnSizing[a.id];
      return Math.min(Math.max((r = a.columnDef.minSize) != null ? r : Oo.minSize, (c = d ?? a.columnDef.size) != null ? c : Oo.size), (s = a.columnDef.maxSize) != null ? s : Oo.maxSize);
    }, a.getStart = ue((r) => [r, Fu(o, r), o.getState().columnSizing], (r, c) => c.slice(0, a.getIndex(r)).reduce((s, d) => s + d.getSize(), 0), ie(o.options, "debugColumns")), a.getAfter = ue((r) => [r, Fu(o, r), o.getState().columnSizing], (r, c) => c.slice(a.getIndex(r) + 1).reduce((s, d) => s + d.getSize(), 0), ie(o.options, "debugColumns")), a.resetSize = () => {
      o.setColumnSizing((r) => {
        let {
          [a.id]: c,
          ...s
        } = r;
        return s;
      });
    }, a.getCanResize = () => {
      var r, c;
      return ((r = a.columnDef.enableResizing) != null ? r : !0) && ((c = o.options.enableColumnResizing) != null ? c : !0);
    }, a.getIsResizing = () => o.getState().columnSizingInfo.isResizingColumn === a.id;
  },
  createHeader: (a, o) => {
    a.getSize = () => {
      let r = 0;
      const c = (s) => {
        if (s.subHeaders.length)
          s.subHeaders.forEach(c);
        else {
          var d;
          r += (d = s.column.getSize()) != null ? d : 0;
        }
      };
      return c(a), r;
    }, a.getStart = () => {
      if (a.index > 0) {
        const r = a.headerGroup.headers[a.index - 1];
        return r.getStart() + r.getSize();
      }
      return 0;
    }, a.getResizeHandler = (r) => {
      const c = o.getColumn(a.column.id), s = c == null ? void 0 : c.getCanResize();
      return (d) => {
        if (!c || !s || (d.persist == null || d.persist(), Ns(d) && d.touches && d.touches.length > 1))
          return;
        const m = a.getSize(), p = a ? a.getLeafHeaders().map((B) => [B.column.id, B.column.getSize()]) : [[c.id, c.getSize()]], v = Ns(d) ? Math.round(d.touches[0].clientX) : d.clientX, S = {}, b = (B, $) => {
          typeof $ == "number" && (o.setColumnSizingInfo((Q) => {
            var te, V;
            const X = o.options.columnResizeDirection === "rtl" ? -1 : 1, q = ($ - ((te = Q == null ? void 0 : Q.startOffset) != null ? te : 0)) * X, F = Math.max(q / ((V = Q == null ? void 0 : Q.startSize) != null ? V : 0), -0.999999);
            return Q.columnSizingStart.forEach((P) => {
              let [ce, _e] = P;
              S[ce] = Math.round(Math.max(_e + _e * F, 0) * 100) / 100;
            }), {
              ...Q,
              deltaOffset: q,
              deltaPercentage: F
            };
          }), (o.options.columnResizeMode === "onChange" || B === "end") && o.setColumnSizing((Q) => ({
            ...Q,
            ...S
          })));
        }, h = (B) => b("move", B), _ = (B) => {
          b("end", B), o.setColumnSizingInfo(($) => ({
            ...$,
            isResizingColumn: !1,
            startOffset: null,
            startSize: null,
            deltaOffset: null,
            deltaPercentage: null,
            columnSizingStart: []
          }));
        }, O = O1(r), N = {
          moveHandler: (B) => h(B.clientX),
          upHandler: (B) => {
            O == null || O.removeEventListener("mousemove", N.moveHandler), O == null || O.removeEventListener("mouseup", N.upHandler), _(B.clientX);
          }
        }, j = {
          moveHandler: (B) => (B.cancelable && (B.preventDefault(), B.stopPropagation()), h(B.touches[0].clientX), !1),
          upHandler: (B) => {
            var $;
            O == null || O.removeEventListener("touchmove", j.moveHandler), O == null || O.removeEventListener("touchend", j.upHandler), B.cancelable && (B.preventDefault(), B.stopPropagation()), _(($ = B.touches[0]) == null ? void 0 : $.clientX);
          }
        }, L = z1() ? {
          passive: !1
        } : !1;
        Ns(d) ? (O == null || O.addEventListener("touchmove", j.moveHandler, L), O == null || O.addEventListener("touchend", j.upHandler, L)) : (O == null || O.addEventListener("mousemove", N.moveHandler, L), O == null || O.addEventListener("mouseup", N.upHandler, L)), o.setColumnSizingInfo((B) => ({
          ...B,
          startOffset: v,
          startSize: m,
          deltaOffset: 0,
          deltaPercentage: 0,
          columnSizingStart: p,
          isResizingColumn: c.id
        }));
      };
    };
  },
  createTable: (a) => {
    a.setColumnSizing = (o) => a.options.onColumnSizingChange == null ? void 0 : a.options.onColumnSizingChange(o), a.setColumnSizingInfo = (o) => a.options.onColumnSizingInfoChange == null ? void 0 : a.options.onColumnSizingInfoChange(o), a.resetColumnSizing = (o) => {
      var r;
      a.setColumnSizing(o ? {} : (r = a.initialState.columnSizing) != null ? r : {});
    }, a.resetHeaderSizeInfo = (o) => {
      var r;
      a.setColumnSizingInfo(o ? As() : (r = a.initialState.columnSizingInfo) != null ? r : As());
    }, a.getTotalSize = () => {
      var o, r;
      return (o = (r = a.getHeaderGroups()[0]) == null ? void 0 : r.headers.reduce((c, s) => c + s.getSize(), 0)) != null ? o : 0;
    }, a.getLeftTotalSize = () => {
      var o, r;
      return (o = (r = a.getLeftHeaderGroups()[0]) == null ? void 0 : r.headers.reduce((c, s) => c + s.getSize(), 0)) != null ? o : 0;
    }, a.getCenterTotalSize = () => {
      var o, r;
      return (o = (r = a.getCenterHeaderGroups()[0]) == null ? void 0 : r.headers.reduce((c, s) => c + s.getSize(), 0)) != null ? o : 0;
    }, a.getRightTotalSize = () => {
      var o, r;
      return (o = (r = a.getRightHeaderGroups()[0]) == null ? void 0 : r.headers.reduce((c, s) => c + s.getSize(), 0)) != null ? o : 0;
    };
  }
};
let wo = null;
function z1() {
  if (typeof wo == "boolean") return wo;
  let a = !1;
  try {
    const o = {
      get passive() {
        return a = !0, !1;
      }
    }, r = () => {
    };
    window.addEventListener("test", r, o), window.removeEventListener("test", r);
  } catch {
    a = !1;
  }
  return wo = a, wo;
}
function Ns(a) {
  return a.type === "touchstart";
}
const M1 = {
  getInitialState: (a) => ({
    columnVisibility: {},
    ...a
  }),
  getDefaultOptions: (a) => ({
    onColumnVisibilityChange: Mt("columnVisibility", a)
  }),
  createColumn: (a, o) => {
    a.toggleVisibility = (r) => {
      a.getCanHide() && o.setColumnVisibility((c) => ({
        ...c,
        [a.id]: r ?? !a.getIsVisible()
      }));
    }, a.getIsVisible = () => {
      var r, c;
      const s = a.columns;
      return (r = s.length ? s.some((d) => d.getIsVisible()) : (c = o.getState().columnVisibility) == null ? void 0 : c[a.id]) != null ? r : !0;
    }, a.getCanHide = () => {
      var r, c;
      return ((r = a.columnDef.enableHiding) != null ? r : !0) && ((c = o.options.enableHiding) != null ? c : !0);
    }, a.getToggleVisibilityHandler = () => (r) => {
      a.toggleVisibility == null || a.toggleVisibility(r.target.checked);
    };
  },
  createRow: (a, o) => {
    a._getAllVisibleCells = ue(() => [a.getAllCells(), o.getState().columnVisibility], (r) => r.filter((c) => c.column.getIsVisible()), ie(o.options, "debugRows")), a.getVisibleCells = ue(() => [a.getLeftVisibleCells(), a.getCenterVisibleCells(), a.getRightVisibleCells()], (r, c, s) => [...r, ...c, ...s], ie(o.options, "debugRows"));
  },
  createTable: (a) => {
    const o = (r, c) => ue(() => [c(), c().filter((s) => s.getIsVisible()).map((s) => s.id).join("_")], (s) => s.filter((d) => d.getIsVisible == null ? void 0 : d.getIsVisible()), ie(a.options, "debugColumns"));
    a.getVisibleFlatColumns = o("getVisibleFlatColumns", () => a.getAllFlatColumns()), a.getVisibleLeafColumns = o("getVisibleLeafColumns", () => a.getAllLeafColumns()), a.getLeftVisibleLeafColumns = o("getLeftVisibleLeafColumns", () => a.getLeftLeafColumns()), a.getRightVisibleLeafColumns = o("getRightVisibleLeafColumns", () => a.getRightLeafColumns()), a.getCenterVisibleLeafColumns = o("getCenterVisibleLeafColumns", () => a.getCenterLeafColumns()), a.setColumnVisibility = (r) => a.options.onColumnVisibilityChange == null ? void 0 : a.options.onColumnVisibilityChange(r), a.resetColumnVisibility = (r) => {
      var c;
      a.setColumnVisibility(r ? {} : (c = a.initialState.columnVisibility) != null ? c : {});
    }, a.toggleAllColumnsVisible = (r) => {
      var c;
      r = (c = r) != null ? c : !a.getIsAllColumnsVisible(), a.setColumnVisibility(a.getAllLeafColumns().reduce((s, d) => ({
        ...s,
        [d.id]: r || !(d.getCanHide != null && d.getCanHide())
      }), {}));
    }, a.getIsAllColumnsVisible = () => !a.getAllLeafColumns().some((r) => !(r.getIsVisible != null && r.getIsVisible())), a.getIsSomeColumnsVisible = () => a.getAllLeafColumns().some((r) => r.getIsVisible == null ? void 0 : r.getIsVisible()), a.getToggleAllColumnsVisibilityHandler = () => (r) => {
      var c;
      a.toggleAllColumnsVisible((c = r.target) == null ? void 0 : c.checked);
    };
  }
};
function Fu(a, o) {
  return o ? o === "center" ? a.getCenterVisibleLeafColumns() : o === "left" ? a.getLeftVisibleLeafColumns() : a.getRightVisibleLeafColumns() : a.getVisibleLeafColumns();
}
const A1 = {
  createTable: (a) => {
    a._getGlobalFacetedRowModel = a.options.getFacetedRowModel && a.options.getFacetedRowModel(a, "__global__"), a.getGlobalFacetedRowModel = () => a.options.manualFiltering || !a._getGlobalFacetedRowModel ? a.getPreFilteredRowModel() : a._getGlobalFacetedRowModel(), a._getGlobalFacetedUniqueValues = a.options.getFacetedUniqueValues && a.options.getFacetedUniqueValues(a, "__global__"), a.getGlobalFacetedUniqueValues = () => a._getGlobalFacetedUniqueValues ? a._getGlobalFacetedUniqueValues() : /* @__PURE__ */ new Map(), a._getGlobalFacetedMinMaxValues = a.options.getFacetedMinMaxValues && a.options.getFacetedMinMaxValues(a, "__global__"), a.getGlobalFacetedMinMaxValues = () => {
      if (a._getGlobalFacetedMinMaxValues)
        return a._getGlobalFacetedMinMaxValues();
    };
  }
}, N1 = {
  getInitialState: (a) => ({
    globalFilter: void 0,
    ...a
  }),
  getDefaultOptions: (a) => ({
    onGlobalFilterChange: Mt("globalFilter", a),
    globalFilterFn: "auto",
    getColumnCanGlobalFilter: (o) => {
      var r;
      const c = (r = a.getCoreRowModel().flatRows[0]) == null || (r = r._getAllCellsByColumnId()[o.id]) == null ? void 0 : r.getValue();
      return typeof c == "string" || typeof c == "number";
    }
  }),
  createColumn: (a, o) => {
    a.getCanGlobalFilter = () => {
      var r, c, s, d;
      return ((r = a.columnDef.enableGlobalFilter) != null ? r : !0) && ((c = o.options.enableGlobalFilter) != null ? c : !0) && ((s = o.options.enableFilters) != null ? s : !0) && ((d = o.options.getColumnCanGlobalFilter == null ? void 0 : o.options.getColumnCanGlobalFilter(a)) != null ? d : !0) && !!a.accessorFn;
    };
  },
  createTable: (a) => {
    a.getGlobalAutoFilterFn = () => Hn.includesString, a.getGlobalFilterFn = () => {
      var o, r;
      const {
        globalFilterFn: c
      } = a.options;
      return Lo(c) ? c : c === "auto" ? a.getGlobalAutoFilterFn() : (o = (r = a.options.filterFns) == null ? void 0 : r[c]) != null ? o : Hn[c];
    }, a.setGlobalFilter = (o) => {
      a.options.onGlobalFilterChange == null || a.options.onGlobalFilterChange(o);
    }, a.resetGlobalFilter = (o) => {
      a.setGlobalFilter(o ? void 0 : a.initialState.globalFilter);
    };
  }
}, j1 = {
  getInitialState: (a) => ({
    expanded: {},
    ...a
  }),
  getDefaultOptions: (a) => ({
    onExpandedChange: Mt("expanded", a),
    paginateExpandedRows: !0
  }),
  createTable: (a) => {
    let o = !1, r = !1;
    a._autoResetExpanded = () => {
      var c, s;
      if (!o) {
        a._queue(() => {
          o = !0;
        });
        return;
      }
      if ((c = (s = a.options.autoResetAll) != null ? s : a.options.autoResetExpanded) != null ? c : !a.options.manualExpanding) {
        if (r) return;
        r = !0, a._queue(() => {
          a.resetExpanded(), r = !1;
        });
      }
    }, a.setExpanded = (c) => a.options.onExpandedChange == null ? void 0 : a.options.onExpandedChange(c), a.toggleAllRowsExpanded = (c) => {
      c ?? !a.getIsAllRowsExpanded() ? a.setExpanded(!0) : a.setExpanded({});
    }, a.resetExpanded = (c) => {
      var s, d;
      a.setExpanded(c ? {} : (s = (d = a.initialState) == null ? void 0 : d.expanded) != null ? s : {});
    }, a.getCanSomeRowsExpand = () => a.getPrePaginationRowModel().flatRows.some((c) => c.getCanExpand()), a.getToggleAllRowsExpandedHandler = () => (c) => {
      c.persist == null || c.persist(), a.toggleAllRowsExpanded();
    }, a.getIsSomeRowsExpanded = () => {
      const c = a.getState().expanded;
      return c === !0 || Object.values(c).some(Boolean);
    }, a.getIsAllRowsExpanded = () => {
      const c = a.getState().expanded;
      return typeof c == "boolean" ? c === !0 : !(!Object.keys(c).length || a.getRowModel().flatRows.some((s) => !s.getIsExpanded()));
    }, a.getExpandedDepth = () => {
      let c = 0;
      return (a.getState().expanded === !0 ? Object.keys(a.getRowModel().rowsById) : Object.keys(a.getState().expanded)).forEach((d) => {
        const m = d.split(".");
        c = Math.max(c, m.length);
      }), c;
    }, a.getPreExpandedRowModel = () => a.getSortedRowModel(), a.getExpandedRowModel = () => (!a._getExpandedRowModel && a.options.getExpandedRowModel && (a._getExpandedRowModel = a.options.getExpandedRowModel(a)), a.options.manualExpanding || !a._getExpandedRowModel ? a.getPreExpandedRowModel() : a._getExpandedRowModel());
  },
  createRow: (a, o) => {
    a.toggleExpanded = (r) => {
      o.setExpanded((c) => {
        var s;
        const d = c === !0 ? !0 : !!(c != null && c[a.id]);
        let m = {};
        if (c === !0 ? Object.keys(o.getRowModel().rowsById).forEach((p) => {
          m[p] = !0;
        }) : m = c, r = (s = r) != null ? s : !d, !d && r)
          return {
            ...m,
            [a.id]: !0
          };
        if (d && !r) {
          const {
            [a.id]: p,
            ...v
          } = m;
          return v;
        }
        return c;
      });
    }, a.getIsExpanded = () => {
      var r;
      const c = o.getState().expanded;
      return !!((r = o.options.getIsRowExpanded == null ? void 0 : o.options.getIsRowExpanded(a)) != null ? r : c === !0 || c != null && c[a.id]);
    }, a.getCanExpand = () => {
      var r, c, s;
      return (r = o.options.getRowCanExpand == null ? void 0 : o.options.getRowCanExpand(a)) != null ? r : ((c = o.options.enableExpanding) != null ? c : !0) && !!((s = a.subRows) != null && s.length);
    }, a.getIsAllParentsExpanded = () => {
      let r = !0, c = a;
      for (; r && c.parentId; )
        c = o.getRow(c.parentId, !0), r = c.getIsExpanded();
      return r;
    }, a.getToggleExpandedHandler = () => {
      const r = a.getCanExpand();
      return () => {
        r && a.toggleExpanded();
      };
    };
  }
}, Ks = 0, $s = 10, js = () => ({
  pageIndex: Ks,
  pageSize: $s
}), U1 = {
  getInitialState: (a) => ({
    ...a,
    pagination: {
      ...js(),
      ...a == null ? void 0 : a.pagination
    }
  }),
  getDefaultOptions: (a) => ({
    onPaginationChange: Mt("pagination", a)
  }),
  createTable: (a) => {
    let o = !1, r = !1;
    a._autoResetPageIndex = () => {
      var c, s;
      if (!o) {
        a._queue(() => {
          o = !0;
        });
        return;
      }
      if ((c = (s = a.options.autoResetAll) != null ? s : a.options.autoResetPageIndex) != null ? c : !a.options.manualPagination) {
        if (r) return;
        r = !0, a._queue(() => {
          a.resetPageIndex(), r = !1;
        });
      }
    }, a.setPagination = (c) => {
      const s = (d) => vl(c, d);
      return a.options.onPaginationChange == null ? void 0 : a.options.onPaginationChange(s);
    }, a.resetPagination = (c) => {
      var s;
      a.setPagination(c ? js() : (s = a.initialState.pagination) != null ? s : js());
    }, a.setPageIndex = (c) => {
      a.setPagination((s) => {
        let d = vl(c, s.pageIndex);
        const m = typeof a.options.pageCount > "u" || a.options.pageCount === -1 ? Number.MAX_SAFE_INTEGER : a.options.pageCount - 1;
        return d = Math.max(0, Math.min(d, m)), {
          ...s,
          pageIndex: d
        };
      });
    }, a.resetPageIndex = (c) => {
      var s, d;
      a.setPageIndex(c ? Ks : (s = (d = a.initialState) == null || (d = d.pagination) == null ? void 0 : d.pageIndex) != null ? s : Ks);
    }, a.resetPageSize = (c) => {
      var s, d;
      a.setPageSize(c ? $s : (s = (d = a.initialState) == null || (d = d.pagination) == null ? void 0 : d.pageSize) != null ? s : $s);
    }, a.setPageSize = (c) => {
      a.setPagination((s) => {
        const d = Math.max(1, vl(c, s.pageSize)), m = s.pageSize * s.pageIndex, p = Math.floor(m / d);
        return {
          ...s,
          pageIndex: p,
          pageSize: d
        };
      });
    }, a.setPageCount = (c) => a.setPagination((s) => {
      var d;
      let m = vl(c, (d = a.options.pageCount) != null ? d : -1);
      return typeof m == "number" && (m = Math.max(-1, m)), {
        ...s,
        pageCount: m
      };
    }), a.getPageOptions = ue(() => [a.getPageCount()], (c) => {
      let s = [];
      return c && c > 0 && (s = [...new Array(c)].fill(null).map((d, m) => m)), s;
    }, ie(a.options, "debugTable")), a.getCanPreviousPage = () => a.getState().pagination.pageIndex > 0, a.getCanNextPage = () => {
      const {
        pageIndex: c
      } = a.getState().pagination, s = a.getPageCount();
      return s === -1 ? !0 : s === 0 ? !1 : c < s - 1;
    }, a.previousPage = () => a.setPageIndex((c) => c - 1), a.nextPage = () => a.setPageIndex((c) => c + 1), a.firstPage = () => a.setPageIndex(0), a.lastPage = () => a.setPageIndex(a.getPageCount() - 1), a.getPrePaginationRowModel = () => a.getExpandedRowModel(), a.getPaginationRowModel = () => (!a._getPaginationRowModel && a.options.getPaginationRowModel && (a._getPaginationRowModel = a.options.getPaginationRowModel(a)), a.options.manualPagination || !a._getPaginationRowModel ? a.getPrePaginationRowModel() : a._getPaginationRowModel()), a.getPageCount = () => {
      var c;
      return (c = a.options.pageCount) != null ? c : Math.ceil(a.getRowCount() / a.getState().pagination.pageSize);
    }, a.getRowCount = () => {
      var c;
      return (c = a.options.rowCount) != null ? c : a.getPrePaginationRowModel().rows.length;
    };
  }
}, Us = () => ({
  top: [],
  bottom: []
}), H1 = {
  getInitialState: (a) => ({
    rowPinning: Us(),
    ...a
  }),
  getDefaultOptions: (a) => ({
    onRowPinningChange: Mt("rowPinning", a)
  }),
  createRow: (a, o) => {
    a.pin = (r, c, s) => {
      const d = c ? a.getLeafRows().map((v) => {
        let {
          id: S
        } = v;
        return S;
      }) : [], m = s ? a.getParentRows().map((v) => {
        let {
          id: S
        } = v;
        return S;
      }) : [], p = /* @__PURE__ */ new Set([...m, a.id, ...d]);
      o.setRowPinning((v) => {
        var S, b;
        if (r === "bottom") {
          var h, _;
          return {
            top: ((h = v == null ? void 0 : v.top) != null ? h : []).filter((j) => !(p != null && p.has(j))),
            bottom: [...((_ = v == null ? void 0 : v.bottom) != null ? _ : []).filter((j) => !(p != null && p.has(j))), ...Array.from(p)]
          };
        }
        if (r === "top") {
          var O, N;
          return {
            top: [...((O = v == null ? void 0 : v.top) != null ? O : []).filter((j) => !(p != null && p.has(j))), ...Array.from(p)],
            bottom: ((N = v == null ? void 0 : v.bottom) != null ? N : []).filter((j) => !(p != null && p.has(j)))
          };
        }
        return {
          top: ((S = v == null ? void 0 : v.top) != null ? S : []).filter((j) => !(p != null && p.has(j))),
          bottom: ((b = v == null ? void 0 : v.bottom) != null ? b : []).filter((j) => !(p != null && p.has(j)))
        };
      });
    }, a.getCanPin = () => {
      var r;
      const {
        enableRowPinning: c,
        enablePinning: s
      } = o.options;
      return typeof c == "function" ? c(a) : (r = c ?? s) != null ? r : !0;
    }, a.getIsPinned = () => {
      const r = [a.id], {
        top: c,
        bottom: s
      } = o.getState().rowPinning, d = r.some((p) => c == null ? void 0 : c.includes(p)), m = r.some((p) => s == null ? void 0 : s.includes(p));
      return d ? "top" : m ? "bottom" : !1;
    }, a.getPinnedIndex = () => {
      var r, c;
      const s = a.getIsPinned();
      if (!s) return -1;
      const d = (r = s === "top" ? o.getTopRows() : o.getBottomRows()) == null ? void 0 : r.map((m) => {
        let {
          id: p
        } = m;
        return p;
      });
      return (c = d == null ? void 0 : d.indexOf(a.id)) != null ? c : -1;
    };
  },
  createTable: (a) => {
    a.setRowPinning = (o) => a.options.onRowPinningChange == null ? void 0 : a.options.onRowPinningChange(o), a.resetRowPinning = (o) => {
      var r, c;
      return a.setRowPinning(o ? Us() : (r = (c = a.initialState) == null ? void 0 : c.rowPinning) != null ? r : Us());
    }, a.getIsSomeRowsPinned = (o) => {
      var r;
      const c = a.getState().rowPinning;
      if (!o) {
        var s, d;
        return !!((s = c.top) != null && s.length || (d = c.bottom) != null && d.length);
      }
      return !!((r = c[o]) != null && r.length);
    }, a._getPinnedRows = (o, r, c) => {
      var s;
      return ((s = a.options.keepPinnedRows) == null || s ? (
        //get all rows that are pinned even if they would not be otherwise visible
        //account for expanded parent rows, but not pagination or filtering
        (r ?? []).map((m) => {
          const p = a.getRow(m, !0);
          return p.getIsAllParentsExpanded() ? p : null;
        })
      ) : (
        //else get only visible rows that are pinned
        (r ?? []).map((m) => o.find((p) => p.id === m))
      )).filter(Boolean).map((m) => ({
        ...m,
        position: c
      }));
    }, a.getTopRows = ue(() => [a.getRowModel().rows, a.getState().rowPinning.top], (o, r) => a._getPinnedRows(o, r, "top"), ie(a.options, "debugRows")), a.getBottomRows = ue(() => [a.getRowModel().rows, a.getState().rowPinning.bottom], (o, r) => a._getPinnedRows(o, r, "bottom"), ie(a.options, "debugRows")), a.getCenterRows = ue(() => [a.getRowModel().rows, a.getState().rowPinning.top, a.getState().rowPinning.bottom], (o, r, c) => {
      const s = /* @__PURE__ */ new Set([...r ?? [], ...c ?? []]);
      return o.filter((d) => !s.has(d.id));
    }, ie(a.options, "debugRows"));
  }
}, V1 = {
  getInitialState: (a) => ({
    rowSelection: {},
    ...a
  }),
  getDefaultOptions: (a) => ({
    onRowSelectionChange: Mt("rowSelection", a),
    enableRowSelection: !0,
    enableMultiRowSelection: !0,
    enableSubRowSelection: !0
    // enableGroupingRowSelection: false,
    // isAdditiveSelectEvent: (e: unknown) => !!e.metaKey,
    // isInclusiveSelectEvent: (e: unknown) => !!e.shiftKey,
  }),
  createTable: (a) => {
    a.setRowSelection = (o) => a.options.onRowSelectionChange == null ? void 0 : a.options.onRowSelectionChange(o), a.resetRowSelection = (o) => {
      var r;
      return a.setRowSelection(o ? {} : (r = a.initialState.rowSelection) != null ? r : {});
    }, a.toggleAllRowsSelected = (o) => {
      a.setRowSelection((r) => {
        o = typeof o < "u" ? o : !a.getIsAllRowsSelected();
        const c = {
          ...r
        }, s = a.getPreGroupedRowModel().flatRows;
        return o ? s.forEach((d) => {
          d.getCanSelect() && (c[d.id] = !0);
        }) : s.forEach((d) => {
          delete c[d.id];
        }), c;
      });
    }, a.toggleAllPageRowsSelected = (o) => a.setRowSelection((r) => {
      const c = typeof o < "u" ? o : !a.getIsAllPageRowsSelected(), s = {
        ...r
      };
      return a.getRowModel().rows.forEach((d) => {
        Is(s, d.id, c, !0, a);
      }), s;
    }), a.getPreSelectedRowModel = () => a.getCoreRowModel(), a.getSelectedRowModel = ue(() => [a.getState().rowSelection, a.getCoreRowModel()], (o, r) => Object.keys(o).length ? Hs(a, r) : {
      rows: [],
      flatRows: [],
      rowsById: {}
    }, ie(a.options, "debugTable")), a.getFilteredSelectedRowModel = ue(() => [a.getState().rowSelection, a.getFilteredRowModel()], (o, r) => Object.keys(o).length ? Hs(a, r) : {
      rows: [],
      flatRows: [],
      rowsById: {}
    }, ie(a.options, "debugTable")), a.getGroupedSelectedRowModel = ue(() => [a.getState().rowSelection, a.getSortedRowModel()], (o, r) => Object.keys(o).length ? Hs(a, r) : {
      rows: [],
      flatRows: [],
      rowsById: {}
    }, ie(a.options, "debugTable")), a.getIsAllRowsSelected = () => {
      const o = a.getFilteredRowModel().flatRows, {
        rowSelection: r
      } = a.getState();
      let c = !!(o.length && Object.keys(r).length);
      return c && o.some((s) => s.getCanSelect() && !r[s.id]) && (c = !1), c;
    }, a.getIsAllPageRowsSelected = () => {
      const o = a.getPaginationRowModel().flatRows.filter((s) => s.getCanSelect()), {
        rowSelection: r
      } = a.getState();
      let c = !!o.length;
      return c && o.some((s) => !r[s.id]) && (c = !1), c;
    }, a.getIsSomeRowsSelected = () => {
      var o;
      const r = Object.keys((o = a.getState().rowSelection) != null ? o : {}).length;
      return r > 0 && r < a.getFilteredRowModel().flatRows.length;
    }, a.getIsSomePageRowsSelected = () => {
      const o = a.getPaginationRowModel().flatRows;
      return a.getIsAllPageRowsSelected() ? !1 : o.filter((r) => r.getCanSelect()).some((r) => r.getIsSelected() || r.getIsSomeSelected());
    }, a.getToggleAllRowsSelectedHandler = () => (o) => {
      a.toggleAllRowsSelected(o.target.checked);
    }, a.getToggleAllPageRowsSelectedHandler = () => (o) => {
      a.toggleAllPageRowsSelected(o.target.checked);
    };
  },
  createRow: (a, o) => {
    a.toggleSelected = (r, c) => {
      const s = a.getIsSelected();
      o.setRowSelection((d) => {
        var m;
        if (r = typeof r < "u" ? r : !s, a.getCanSelect() && s === r)
          return d;
        const p = {
          ...d
        };
        return Is(p, a.id, r, (m = c == null ? void 0 : c.selectChildren) != null ? m : !0, o), p;
      });
    }, a.getIsSelected = () => {
      const {
        rowSelection: r
      } = o.getState();
      return pf(a, r);
    }, a.getIsSomeSelected = () => {
      const {
        rowSelection: r
      } = o.getState();
      return Js(a, r) === "some";
    }, a.getIsAllSubRowsSelected = () => {
      const {
        rowSelection: r
      } = o.getState();
      return Js(a, r) === "all";
    }, a.getCanSelect = () => {
      var r;
      return typeof o.options.enableRowSelection == "function" ? o.options.enableRowSelection(a) : (r = o.options.enableRowSelection) != null ? r : !0;
    }, a.getCanSelectSubRows = () => {
      var r;
      return typeof o.options.enableSubRowSelection == "function" ? o.options.enableSubRowSelection(a) : (r = o.options.enableSubRowSelection) != null ? r : !0;
    }, a.getCanMultiSelect = () => {
      var r;
      return typeof o.options.enableMultiRowSelection == "function" ? o.options.enableMultiRowSelection(a) : (r = o.options.enableMultiRowSelection) != null ? r : !0;
    }, a.getToggleSelectedHandler = () => {
      const r = a.getCanSelect();
      return (c) => {
        var s;
        r && a.toggleSelected((s = c.target) == null ? void 0 : s.checked);
      };
    };
  }
}, Is = (a, o, r, c, s) => {
  var d;
  const m = s.getRow(o, !0);
  r ? (m.getCanMultiSelect() || Object.keys(a).forEach((p) => delete a[p]), m.getCanSelect() && (a[o] = !0)) : delete a[o], c && (d = m.subRows) != null && d.length && m.getCanSelectSubRows() && m.subRows.forEach((p) => Is(a, p.id, r, c, s));
};
function Hs(a, o) {
  const r = a.getState().rowSelection, c = [], s = {}, d = function(m, p) {
    return m.map((v) => {
      var S;
      const b = pf(v, r);
      if (b && (c.push(v), s[v.id] = v), (S = v.subRows) != null && S.length && (v = {
        ...v,
        subRows: d(v.subRows)
      }), b)
        return v;
    }).filter(Boolean);
  };
  return {
    rows: d(o.rows),
    flatRows: c,
    rowsById: s
  };
}
function pf(a, o) {
  var r;
  return (r = o[a.id]) != null ? r : !1;
}
function Js(a, o, r) {
  var c;
  if (!((c = a.subRows) != null && c.length)) return !1;
  let s = !0, d = !1;
  return a.subRows.forEach((m) => {
    if (!(d && !s) && (m.getCanSelect() && (pf(m, o) ? d = !0 : s = !1), m.subRows && m.subRows.length)) {
      const p = Js(m, o);
      p === "all" ? d = !0 : (p === "some" && (d = !0), s = !1);
    }
  }), s ? "all" : d ? "some" : !1;
}
const Ps = /([0-9]+)/gm, L1 = (a, o, r) => Fv(Sl(a.getValue(r)).toLowerCase(), Sl(o.getValue(r)).toLowerCase()), B1 = (a, o, r) => Fv(Sl(a.getValue(r)), Sl(o.getValue(r))), G1 = (a, o, r) => vf(Sl(a.getValue(r)).toLowerCase(), Sl(o.getValue(r)).toLowerCase()), q1 = (a, o, r) => vf(Sl(a.getValue(r)), Sl(o.getValue(r))), Y1 = (a, o, r) => {
  const c = a.getValue(r), s = o.getValue(r);
  return c > s ? 1 : c < s ? -1 : 0;
}, X1 = (a, o, r) => vf(a.getValue(r), o.getValue(r));
function vf(a, o) {
  return a === o ? 0 : a > o ? 1 : -1;
}
function Sl(a) {
  return typeof a == "number" ? isNaN(a) || a === 1 / 0 || a === -1 / 0 ? "" : String(a) : typeof a == "string" ? a : "";
}
function Fv(a, o) {
  const r = a.split(Ps).filter(Boolean), c = o.split(Ps).filter(Boolean);
  for (; r.length && c.length; ) {
    const s = r.shift(), d = c.shift(), m = parseInt(s, 10), p = parseInt(d, 10), v = [m, p].sort();
    if (isNaN(v[0])) {
      if (s > d)
        return 1;
      if (d > s)
        return -1;
      continue;
    }
    if (isNaN(v[1]))
      return isNaN(m) ? -1 : 1;
    if (m > p)
      return 1;
    if (p > m)
      return -1;
  }
  return r.length - c.length;
}
const Yu = {
  alphanumeric: L1,
  alphanumericCaseSensitive: B1,
  text: G1,
  textCaseSensitive: q1,
  datetime: Y1,
  basic: X1
}, Q1 = {
  getInitialState: (a) => ({
    sorting: [],
    ...a
  }),
  getDefaultColumnDef: () => ({
    sortingFn: "auto",
    sortUndefined: 1
  }),
  getDefaultOptions: (a) => ({
    onSortingChange: Mt("sorting", a),
    isMultiSortEvent: (o) => o.shiftKey
  }),
  createColumn: (a, o) => {
    a.getAutoSortingFn = () => {
      const r = o.getFilteredRowModel().flatRows.slice(10);
      let c = !1;
      for (const s of r) {
        const d = s == null ? void 0 : s.getValue(a.id);
        if (Object.prototype.toString.call(d) === "[object Date]")
          return Yu.datetime;
        if (typeof d == "string" && (c = !0, d.split(Ps).length > 1))
          return Yu.alphanumeric;
      }
      return c ? Yu.text : Yu.basic;
    }, a.getAutoSortDir = () => {
      const r = o.getFilteredRowModel().flatRows[0];
      return typeof (r == null ? void 0 : r.getValue(a.id)) == "string" ? "asc" : "desc";
    }, a.getSortingFn = () => {
      var r, c;
      if (!a)
        throw new Error();
      return Lo(a.columnDef.sortingFn) ? a.columnDef.sortingFn : a.columnDef.sortingFn === "auto" ? a.getAutoSortingFn() : (r = (c = o.options.sortingFns) == null ? void 0 : c[a.columnDef.sortingFn]) != null ? r : Yu[a.columnDef.sortingFn];
    }, a.toggleSorting = (r, c) => {
      const s = a.getNextSortingOrder(), d = typeof r < "u" && r !== null;
      o.setSorting((m) => {
        const p = m == null ? void 0 : m.find((O) => O.id === a.id), v = m == null ? void 0 : m.findIndex((O) => O.id === a.id);
        let S = [], b, h = d ? r : s === "desc";
        if (m != null && m.length && a.getCanMultiSort() && c ? p ? b = "toggle" : b = "add" : m != null && m.length && v !== m.length - 1 ? b = "replace" : p ? b = "toggle" : b = "replace", b === "toggle" && (d || s || (b = "remove")), b === "add") {
          var _;
          S = [...m, {
            id: a.id,
            desc: h
          }], S.splice(0, S.length - ((_ = o.options.maxMultiSortColCount) != null ? _ : Number.MAX_SAFE_INTEGER));
        } else b === "toggle" ? S = m.map((O) => O.id === a.id ? {
          ...O,
          desc: h
        } : O) : b === "remove" ? S = m.filter((O) => O.id !== a.id) : S = [{
          id: a.id,
          desc: h
        }];
        return S;
      });
    }, a.getFirstSortDir = () => {
      var r, c;
      return ((r = (c = a.columnDef.sortDescFirst) != null ? c : o.options.sortDescFirst) != null ? r : a.getAutoSortDir() === "desc") ? "desc" : "asc";
    }, a.getNextSortingOrder = (r) => {
      var c, s;
      const d = a.getFirstSortDir(), m = a.getIsSorted();
      return m ? m !== d && ((c = o.options.enableSortingRemoval) == null || c) && // If enableSortRemove, enable in general
      (!(r && (s = o.options.enableMultiRemove) != null) || s) ? !1 : m === "desc" ? "asc" : "desc" : d;
    }, a.getCanSort = () => {
      var r, c;
      return ((r = a.columnDef.enableSorting) != null ? r : !0) && ((c = o.options.enableSorting) != null ? c : !0) && !!a.accessorFn;
    }, a.getCanMultiSort = () => {
      var r, c;
      return (r = (c = a.columnDef.enableMultiSort) != null ? c : o.options.enableMultiSort) != null ? r : !!a.accessorFn;
    }, a.getIsSorted = () => {
      var r;
      const c = (r = o.getState().sorting) == null ? void 0 : r.find((s) => s.id === a.id);
      return c ? c.desc ? "desc" : "asc" : !1;
    }, a.getSortIndex = () => {
      var r, c;
      return (r = (c = o.getState().sorting) == null ? void 0 : c.findIndex((s) => s.id === a.id)) != null ? r : -1;
    }, a.clearSorting = () => {
      o.setSorting((r) => r != null && r.length ? r.filter((c) => c.id !== a.id) : []);
    }, a.getToggleSortingHandler = () => {
      const r = a.getCanSort();
      return (c) => {
        r && (c.persist == null || c.persist(), a.toggleSorting == null || a.toggleSorting(void 0, a.getCanMultiSort() ? o.options.isMultiSortEvent == null ? void 0 : o.options.isMultiSortEvent(c) : !1));
      };
    };
  },
  createTable: (a) => {
    a.setSorting = (o) => a.options.onSortingChange == null ? void 0 : a.options.onSortingChange(o), a.resetSorting = (o) => {
      var r, c;
      a.setSorting(o ? [] : (r = (c = a.initialState) == null ? void 0 : c.sorting) != null ? r : []);
    }, a.getPreSortedRowModel = () => a.getGroupedRowModel(), a.getSortedRowModel = () => (!a._getSortedRowModel && a.options.getSortedRowModel && (a._getSortedRowModel = a.options.getSortedRowModel(a)), a.options.manualSorting || !a._getSortedRowModel ? a.getPreSortedRowModel() : a._getSortedRowModel());
  }
}, F1 = [
  f1,
  M1,
  T1,
  D1,
  g1,
  m1,
  A1,
  //depends on ColumnFaceting
  N1,
  //depends on ColumnFiltering
  Q1,
  x1,
  //depends on RowSorting
  j1,
  U1,
  H1,
  V1,
  w1
];
function Z1(a) {
  var o, r;
  const c = [...F1, ...(o = a._features) != null ? o : []];
  let s = {
    _features: c
  };
  const d = s._features.reduce((_, O) => Object.assign(_, O.getDefaultOptions == null ? void 0 : O.getDefaultOptions(s)), {}), m = (_) => s.options.mergeOptions ? s.options.mergeOptions(d, _) : {
    ...d,
    ..._
  };
  let v = {
    ...{},
    ...(r = a.initialState) != null ? r : {}
  };
  s._features.forEach((_) => {
    var O;
    v = (O = _.getInitialState == null ? void 0 : _.getInitialState(v)) != null ? O : v;
  });
  const S = [];
  let b = !1;
  const h = {
    _features: c,
    options: {
      ...d,
      ...a
    },
    initialState: v,
    _queue: (_) => {
      S.push(_), b || (b = !0, Promise.resolve().then(() => {
        for (; S.length; )
          S.shift()();
        b = !1;
      }).catch((O) => setTimeout(() => {
        throw O;
      })));
    },
    reset: () => {
      s.setState(s.initialState);
    },
    setOptions: (_) => {
      const O = vl(_, s.options);
      s.options = m(O);
    },
    getState: () => s.options.state,
    setState: (_) => {
      s.options.onStateChange == null || s.options.onStateChange(_);
    },
    _getRowId: (_, O, N) => {
      var j;
      return (j = s.options.getRowId == null ? void 0 : s.options.getRowId(_, O, N)) != null ? j : `${N ? [N.id, O].join(".") : O}`;
    },
    getCoreRowModel: () => (s._getCoreRowModel || (s._getCoreRowModel = s.options.getCoreRowModel(s)), s._getCoreRowModel()),
    // The final calls start at the bottom of the model,
    // expanded rows, which then work their way up
    getRowModel: () => s.getPaginationRowModel(),
    //in next version, we should just pass in the row model as the optional 2nd arg
    getRow: (_, O) => {
      let N = (O ? s.getPrePaginationRowModel() : s.getRowModel()).rowsById[_];
      if (!N && (N = s.getCoreRowModel().rowsById[_], !N))
        throw new Error();
      return N;
    },
    _getDefaultColumnDef: ue(() => [s.options.defaultColumn], (_) => {
      var O;
      return _ = (O = _) != null ? O : {}, {
        header: (N) => {
          const j = N.header.column.columnDef;
          return j.accessorKey ? j.accessorKey : j.accessorFn ? j.id : null;
        },
        // footer: props => props.header.column.id,
        cell: (N) => {
          var j, L;
          return (j = (L = N.renderValue()) == null || L.toString == null ? void 0 : L.toString()) != null ? j : null;
        },
        ...s._features.reduce((N, j) => Object.assign(N, j.getDefaultColumnDef == null ? void 0 : j.getDefaultColumnDef()), {}),
        ..._
      };
    }, ie(a, "debugColumns")),
    _getColumnDefs: () => s.options.columns,
    getAllColumns: ue(() => [s._getColumnDefs()], (_) => {
      const O = function(N, j, L) {
        return L === void 0 && (L = 0), N.map((B) => {
          const $ = s1(s, B, L, j), Q = B;
          return $.columns = Q.columns ? O(Q.columns, $, L + 1) : [], $;
        });
      };
      return O(_);
    }, ie(a, "debugColumns")),
    getAllFlatColumns: ue(() => [s.getAllColumns()], (_) => _.flatMap((O) => O.getFlatColumns()), ie(a, "debugColumns")),
    _getAllFlatColumnsById: ue(() => [s.getAllFlatColumns()], (_) => _.reduce((O, N) => (O[N.id] = N, O), {}), ie(a, "debugColumns")),
    getAllLeafColumns: ue(() => [s.getAllColumns(), s._getOrderColumnsFn()], (_, O) => {
      let N = _.flatMap((j) => j.getLeafColumns());
      return O(N);
    }, ie(a, "debugColumns")),
    getColumn: (_) => s._getAllFlatColumnsById()[_]
  };
  Object.assign(s, h);
  for (let _ = 0; _ < s._features.length; _++) {
    const O = s._features[_];
    O == null || O.createTable == null || O.createTable(s);
  }
  return s;
}
function K1() {
  return (a) => ue(() => [a.options.data], (o) => {
    const r = {
      rows: [],
      flatRows: [],
      rowsById: {}
    }, c = function(s, d, m) {
      d === void 0 && (d = 0);
      const p = [];
      for (let S = 0; S < s.length; S++) {
        const b = d1(a, a._getRowId(s[S], S, m), s[S], S, d, void 0, m == null ? void 0 : m.id);
        if (r.flatRows.push(b), r.rowsById[b.id] = b, p.push(b), a.options.getSubRows) {
          var v;
          b.originalSubRows = a.options.getSubRows(s[S], S), (v = b.originalSubRows) != null && v.length && (b.subRows = c(b.originalSubRows, d + 1, b));
        }
      }
      return p;
    };
    return r.rows = c(o), r;
  }, ie(a.options, "debugTable", "getRowModel", () => a._autoResetPageIndex()));
}
/**
   * react-table
   *
   * Copyright (c) TanStack
   *
   * This source code is licensed under the MIT license found in the
   * LICENSE.md file in the root directory of this source tree.
   *
   * @license MIT
   */
function gv(a, o) {
  return a ? $1(a) ? /* @__PURE__ */ w.createElement(a, o) : a : null;
}
function $1(a) {
  return I1(a) || typeof a == "function" || J1(a);
}
function I1(a) {
  return typeof a == "function" && (() => {
    const o = Object.getPrototypeOf(a);
    return o.prototype && o.prototype.isReactComponent;
  })();
}
function J1(a) {
  return typeof a == "object" && typeof a.$$typeof == "symbol" && ["react.memo", "react.forward_ref"].includes(a.$$typeof.description);
}
function P1(a) {
  const o = {
    state: {},
    // Dummy state
    onStateChange: () => {
    },
    // noop
    renderFallbackValue: null,
    ...a
  }, [r] = w.useState(() => ({
    current: Z1(o)
  })), [c, s] = w.useState(() => r.current.initialState);
  return r.current.setOptions((d) => ({
    ...d,
    ...a,
    state: {
      ...c,
      ...a.state
    },
    // Similarly, we'll maintain both our internal state and any user-provided
    // state.
    onStateChange: (m) => {
      s(m), a.onStateChange == null || a.onStateChange(m);
    }
  })), r.current;
}
/**
 * @license lucide-react v0.468.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const k1 = (a) => a.replace(/([a-z0-9])([A-Z])/g, "$1-$2").toLowerCase(), Zv = (...a) => a.filter((o, r, c) => !!o && o.trim() !== "" && c.indexOf(o) === r).join(" ").trim();
/**
 * @license lucide-react v0.468.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
var W1 = {
  xmlns: "http://www.w3.org/2000/svg",
  width: 24,
  height: 24,
  viewBox: "0 0 24 24",
  fill: "none",
  stroke: "currentColor",
  strokeWidth: 2,
  strokeLinecap: "round",
  strokeLinejoin: "round"
};
/**
 * @license lucide-react v0.468.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const e_ = w.forwardRef(
  ({
    color: a = "currentColor",
    size: o = 24,
    strokeWidth: r = 2,
    absoluteStrokeWidth: c,
    className: s = "",
    children: d,
    iconNode: m,
    ...p
  }, v) => w.createElement(
    "svg",
    {
      ref: v,
      ...W1,
      width: o,
      height: o,
      stroke: a,
      strokeWidth: c ? Number(r) * 24 / Number(o) : r,
      className: Zv("lucide", s),
      ...p
    },
    [
      ...m.map(([S, b]) => w.createElement(S, b)),
      ...Array.isArray(d) ? d : [d]
    ]
  )
);
/**
 * @license lucide-react v0.468.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const Bo = (a, o) => {
  const r = w.forwardRef(
    ({ className: c, ...s }, d) => w.createElement(e_, {
      ref: d,
      iconNode: o,
      className: Zv(`lucide-${k1(a)}`, c),
      ...s
    })
  );
  return r.displayName = `${a}`, r;
};
/**
 * @license lucide-react v0.468.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const Ho = Bo("ChevronRight", [
  ["path", { d: "m9 18 6-6-6-6", key: "mthhwq" }]
]);
/**
 * @license lucide-react v0.468.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const t_ = Bo("RefreshCw", [
  ["path", { d: "M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8", key: "v9h5vc" }],
  ["path", { d: "M21 3v5h-5", key: "1q7to0" }],
  ["path", { d: "M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16", key: "3uifl3" }],
  ["path", { d: "M8 16H3v5", key: "1cv678" }]
]);
/**
 * @license lucide-react v0.468.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const n_ = Bo("ShieldCheck", [
  [
    "path",
    {
      d: "M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z",
      key: "oel41y"
    }
  ],
  ["path", { d: "m9 12 2 2 4-4", key: "dzmm74" }]
]);
/**
 * @license lucide-react v0.468.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const l_ = Bo("X", [
  ["path", { d: "M18 6 6 18", key: "1bl5f8" }],
  ["path", { d: "m6 6 12 12", key: "d8bk6v" }]
]), a_ = "praxis-control", u_ = "code.control_resources.read";
function i_(a) {
  if (!a || typeof a.locale != "string" || typeof a.hasCapability != "function" || typeof a.request != "function")
    throw new TypeError("Praxis Control host contract is invalid");
}
class Ln extends Error {
  constructor(o, r, c) {
    super(r), this.status = o, this.code = r, this.retryAfterSeconds = c, this.name = "ApiFailure";
  }
}
const o_ = "/api/control-management/v1", r_ = /^[\p{L}\p{N}][\p{L}\p{N}_.:-]{0,190}$/u, c_ = /* @__PURE__ */ new Set(["provisioning", "ready", "stopping", "stopped", "failed"]), s_ = /* @__PURE__ */ new Set(["active", "deleting"]), f_ = /* @__PURE__ */ new Set(["local_docker", "remote_docker", "kubernetes"]);
class d_ {
  constructor(o) {
    this.host = o;
  }
  async listRuntimes(o, r) {
    const c = await this.request(`/runtimes?${mv(o, "runtime")}`, r);
    return g_(await pv(c));
  }
  async listWorkspaces(o, r) {
    const c = await this.request(`/workspaces?${mv(o, "workspace")}`, r);
    return m_(await pv(c));
  }
  request(o, r) {
    return this.host.request({
      audience: a_,
      path: o_ + o,
      init: { method: "GET", headers: { Accept: "application/json" }, signal: r }
    });
  }
}
function g_(a) {
  const o = Kv(a);
  return { ...o, items: o.items.map(p_) };
}
function m_(a) {
  const o = Kv(a);
  return { ...o, items: o.items.map(v_) };
}
function Kv(a) {
  return (!Go(a) || !hf(a, ["items", "page", "page_size", "total"]) || !Array.isArray(a.items) || a.items.length > 100 || !pn(a.page) || !pn(a.page_size) || a.page_size > 100 || !Iv(a.total) || a.items.length > a.page_size || a.page > 1e5) && hl(), { items: a.items, page: a.page, pageSize: a.page_size, total: a.total };
}
function p_(a) {
  Go(a) || hl(), (!b_(a, ["runtime_id", "user_id", "execution_profile", "driver", "image_reference", "image_digest", "cpu_count", "memory_bytes", "volume_bytes", "pid_limit", "idle_timeout_ms", "read_only_root_fs", "security_profile_revision", "network_policy_revision", "fencing_revision", "state", "created_at_ms", "updated_at_ms"], ["node_id", "observed_at_ms"]) || !Jt(a.runtime_id) || !Jt(a.user_id) || !Jt(a.execution_profile) || !f_.has(a.driver) || !y_(a.image_reference, 512) || !S_(a.image_digest) || !pn(a.cpu_count) || a.cpu_count > 64 || !pn(a.memory_bytes) || !pn(a.volume_bytes) || !pn(a.pid_limit) || a.pid_limit > 32768 || !pn(a.idle_timeout_ms) || typeof a.read_only_root_fs != "boolean" || !Jt(a.security_profile_revision) || !Jt(a.network_policy_revision) || !pn(a.fencing_revision) || !c_.has(a.state) || !Zu(a.created_at_ms) || !Zu(a.updated_at_ms) || a.updated_at_ms < a.created_at_ms || "observed_at_ms" in a && (!Zu(a.observed_at_ms) || a.observed_at_ms < a.created_at_ms)) && hl();
  const c = a.driver;
  return (c === "remote_docker" ? !Jt(a.node_id) : "node_id" in a) && hl(), a.state === "ready" && !("observed_at_ms" in a) && hl(), {
    runtimeId: a.runtime_id,
    userId: a.user_id,
    executionProfile: a.execution_profile,
    driver: c,
    ...typeof a.node_id == "string" ? { nodeId: a.node_id } : {},
    imageReference: a.image_reference,
    imageDigest: a.image_digest,
    cpuCount: a.cpu_count,
    memoryBytes: a.memory_bytes,
    volumeBytes: a.volume_bytes,
    pidLimit: a.pid_limit,
    idleTimeoutMilliseconds: a.idle_timeout_ms,
    readOnlyRootFS: a.read_only_root_fs,
    securityProfileRevision: a.security_profile_revision,
    networkPolicyRevision: a.network_policy_revision,
    fencingRevision: a.fencing_revision,
    state: a.state,
    ...typeof a.observed_at_ms == "number" ? { observedAtMilliseconds: a.observed_at_ms } : {},
    createdAtMilliseconds: a.created_at_ms,
    updatedAtMilliseconds: a.updated_at_ms
  };
}
function v_(a) {
  const o = ["workspace_id", "runtime_id", "user_id", "execution_profile", "relative_path", "state", "created_at_ms", "updated_at_ms"];
  return (!Go(a) || !hf(a, o) || !Jt(a.workspace_id) || !Jt(a.runtime_id) || !Jt(a.user_id) || !Jt(a.execution_profile) || a.relative_path !== `/workspaces/${a.workspace_id}` || !s_.has(a.state) || !Zu(a.created_at_ms) || !Zu(a.updated_at_ms) || a.updated_at_ms < a.created_at_ms) && hl(), {
    workspaceId: a.workspace_id,
    runtimeId: a.runtime_id,
    userId: a.user_id,
    executionProfile: a.execution_profile,
    relativePath: a.relative_path,
    state: a.state,
    createdAtMilliseconds: a.created_at_ms,
    updatedAtMilliseconds: a.updated_at_ms
  };
}
function mv(a, o) {
  if (!pn(a.page) || a.page > 1e5 || !pn(a.pageSize) || a.pageSize > 100 || !["updated_at", "created_at", "state", "user_id"].includes(a.sort) || !["asc", "desc"].includes(a.direction)) throw new Ln(400, "invalid_request");
  const r = new URLSearchParams({ page: String(a.page), page_size: String(a.pageSize), sort: a.sort, direction: a.direction });
  if (o === "runtime" && a.runtimeId || o === "workspace" && a.driver) throw new Ln(400, "invalid_request");
  return a.state && r.set("state", a.state), o === "runtime" && a.driver && r.set("driver", a.driver), o === "workspace" && a.runtimeId && (Vs(a.runtimeId), r.set("runtime_id", a.runtimeId)), a.userId && (Vs(a.userId), r.set("user_id", a.userId)), a.executionProfile && (Vs(a.executionProfile), r.set("execution_profile", a.executionProfile)), r.toString();
}
async function pv(a) {
  var r, c;
  if (!a.ok) throw await h_(a);
  ((c = (r = a.headers.get("Content-Type")) == null ? void 0 : r.split(";", 1)[0]) == null ? void 0 : c.trim().toLowerCase()) !== "application/json" && hl();
  const o = await $v(a, 256 * 1024);
  try {
    return JSON.parse(o);
  } catch {
    hl();
  }
}
async function h_(a) {
  let o = "request_failed";
  try {
    const c = JSON.parse(await $v(a, 8192));
    Go(c) && hf(c, ["error"]) && __(c.error) && (o = c.error);
  } catch {
  }
  const r = Number(a.headers.get("Retry-After"));
  return new Ln(a.status, o, Number.isFinite(r) && r > 0 ? Math.min(r, 3600) : void 0);
}
async function $v(a, o) {
  const r = Number(a.headers.get("Content-Length"));
  if (Number.isFinite(r) && r > o) throw new Ln(502, "response_too_large");
  if (!a.body) return "";
  const c = a.body.getReader(), s = new TextDecoder();
  let d = 0, m = "";
  for (; ; ) {
    const { done: p, value: v } = await c.read();
    if (p) break;
    if (d += v.byteLength, d > o)
      throw await c.cancel(), new Ln(502, "response_too_large");
    m += s.decode(v, { stream: !0 });
  }
  return m + s.decode();
}
function Vs(a) {
  if (!Jt(a)) throw new Ln(400, "invalid_request");
}
function Jt(a) {
  return typeof a == "string" && r_.test(a);
}
function y_(a, o) {
  return typeof a == "string" && a.length > 0 && a.length <= o && !/[\u0000-\u001f\u007f]/.test(a);
}
function S_(a) {
  return typeof a == "string" && /^sha256:[0-9a-f]{64}$/.test(a);
}
function Zu(a) {
  return Iv(a) && a >= 9466848e5 && a <= 41024448e5;
}
function pn(a) {
  return typeof a == "number" && Number.isSafeInteger(a) && a > 0;
}
function Iv(a) {
  return typeof a == "number" && Number.isSafeInteger(a) && a >= 0;
}
function __(a) {
  return typeof a == "string" && /^[a-z][a-z0-9_]{0,63}$/.test(a);
}
function Go(a) {
  return typeof a == "object" && a !== null && !Array.isArray(a);
}
function hf(a, o) {
  const r = Object.keys(a).sort(), c = [...o].sort();
  return r.length === c.length && r.every((s, d) => s === c[d]);
}
function b_(a, o, r) {
  const c = Object.keys(a);
  return o.every((s) => c.includes(s)) && c.every((s) => o.includes(s) || r.includes(s));
}
function hl() {
  throw new Ln(502, "invalid_response");
}
var Jv = !!(typeof window < "u" && window.document && window.document.createElement), C_ = Object.defineProperty, Qa = (a, o) => C_(a, "name", { value: o, configurable: !0 });
function yl(a, o, { checkForDefaultPrevented: r = !0 } = {}) {
  return /* @__PURE__ */ Qa(function(s) {
    if (a == null || a(s), r === !1 || !s || !s.defaultPrevented)
      return o == null ? void 0 : o(s);
  }, "handleEvent");
}
Qa(yl, "composeEventHandlers");
function E_(a) {
  var o;
  if (!Jv)
    throw new Error("Cannot access window outside of the DOM");
  return ((o = a == null ? void 0 : a.ownerDocument) == null ? void 0 : o.defaultView) ?? window;
}
Qa(E_, "getOwnerWindow");
function ks(a) {
  if (!Jv)
    throw new Error("Cannot access document outside of the DOM");
  return (a == null ? void 0 : a.ownerDocument) ?? document;
}
Qa(ks, "getOwnerDocument");
function Pv(a, o = !1) {
  const { activeElement: r } = ks(a);
  if (!(r != null && r.nodeName))
    return null;
  if (kv(r) && r.contentDocument)
    return Pv(r.contentDocument.body, o);
  if (o) {
    const c = r.getAttribute("aria-activedescendant");
    if (c) {
      const s = ks(r).getElementById(c);
      if (s)
        return s;
    }
  }
  return r;
}
Qa(Pv, "getActiveElement");
function kv(a) {
  return a.tagName === "IFRAME";
}
Qa(kv, "isFrame");
var x_ = Object.defineProperty, yf = (a, o) => x_(a, "name", { value: o, configurable: !0 });
function Ws(a, o) {
  if (typeof a == "function")
    return a(o);
  a != null && (a.current = o);
}
yf(Ws, "setRef");
function Wv(...a) {
  return (o) => {
    let r = !1;
    const c = a.map((s) => {
      const d = Ws(s, o);
      return !r && typeof d == "function" && (r = !0), d;
    });
    if (r)
      return () => {
        for (let s = 0; s < c.length; s++) {
          const d = c[s];
          typeof d == "function" ? d() : Ws(a[s], null);
        }
      };
  };
}
yf(Wv, "composeRefs");
function Fa(...a) {
  return w.useCallback(Wv(...a), a);
}
yf(Fa, "useComposedRefs");
var R_ = Object.defineProperty, Yt = (a, o) => R_(a, "name", { value: o, configurable: !0 });
// @__NO_SIDE_EFFECTS__
function T_(a, o) {
  const r = w.createContext(o);
  r.displayName = a + "Context";
  const c = /* @__PURE__ */ Yt((d) => {
    const { children: m, ...p } = d, v = w.useMemo(() => p, Object.values(p));
    return /* @__PURE__ */ E.jsx(r.Provider, { value: v, children: m });
  }, "Provider");
  c.displayName = a + "Provider";
  function s(d, m = {}) {
    const { optional: p = !1 } = m, v = w.useContext(r);
    if (v) return v;
    if (o !== void 0) return o;
    if (!p)
      throw new Error(`\`${d}\` must be used within \`${a}\``);
  }
  return Yt(s, "useContext"), [c, s];
}
Yt(T_, "createContext");
// @__NO_SIDE_EFFECTS__
function eh(a, o = []) {
  let r = [];
  function c(d, m) {
    const p = w.createContext(m);
    p.displayName = d + "Context";
    const v = r.length;
    r = [...r, m];
    const S = /* @__PURE__ */ Yt((h) => {
      var B;
      const { scope: _, children: O, ...N } = h, j = ((B = _ == null ? void 0 : _[a]) == null ? void 0 : B[v]) || p, L = w.useMemo(() => N, Object.values(N));
      return /* @__PURE__ */ E.jsx(j.Provider, { value: L, children: O });
    }, "Provider");
    S.displayName = d + "Provider";
    function b(h, _, O = {}) {
      var B;
      const { optional: N = !1 } = O, j = ((B = _ == null ? void 0 : _[a]) == null ? void 0 : B[v]) || p, L = w.useContext(j);
      if (L) return L;
      if (m !== void 0) return m;
      if (!N)
        throw new Error(`\`${h}\` must be used within \`${d}\``);
    }
    return Yt(b, "useContext"), [S, b];
  }
  Yt(c, "createContext");
  const s = /* @__PURE__ */ Yt(() => {
    const d = r.map((m) => w.createContext(m));
    return /* @__PURE__ */ Yt(function(p) {
      const v = (p == null ? void 0 : p[a]) || d;
      return w.useMemo(
        () => ({ [`__scope${a}`]: { ...p, [a]: v } }),
        [p, v]
      );
    }, "useScope");
  }, "createScope");
  return s.scopeName = a, [c, th(s, ...o)];
}
Yt(eh, "createContextScope");
function th(...a) {
  const o = a[0];
  if (a.length === 1) return o;
  const r = /* @__PURE__ */ Yt(() => {
    const c = a.map((s) => ({
      useScope: s(),
      scopeName: s.scopeName
    }));
    return /* @__PURE__ */ Yt(function(d) {
      const m = c.reduce((p, { useScope: v, scopeName: S }) => {
        const h = v(d)[`__scope${S}`];
        return { ...p, ...h };
      }, {});
      return w.useMemo(() => ({ [`__scope${o.scopeName}`]: m }), [m]);
    }, "useComposedScopes");
  }, "createScope");
  return r.scopeName = o.scopeName, r;
}
Yt(th, "composeContextScopes");
var kt = globalThis != null && globalThis.document ? w.useLayoutEffect : () => {
}, D_ = Object.defineProperty, O_ = (a, o) => D_(a, "name", { value: o, configurable: !0 }), w_ = Fl[" useId ".trim().toString()] || (() => {
}), z_ = 0;
function Vo(a) {
  const [o, r] = w.useState(w_());
  return kt(() => {
    a || r((c) => c ?? String(z_++));
  }, [a]), a || (o ? `radix-${o}` : "");
}
O_(Vo, "useId");
var M_ = Object.defineProperty, A_ = (a, o) => M_(a, "name", { value: o, configurable: !0 }), vv = Fl[" useEffectEvent ".trim().toString()], hv = Fl[" useInsertionEffect ".trim().toString()];
function nh(a) {
  if (typeof vv == "function")
    return vv(a);
  const o = w.useRef(() => {
    throw new Error("Cannot call an event handler while rendering.");
  });
  return typeof hv == "function" ? hv(() => {
    o.current = a;
  }) : kt(() => {
    o.current = a;
  }), w.useMemo(() => ((...r) => {
    var c;
    return (c = o.current) == null ? void 0 : c.call(o, ...r);
  }), []);
}
A_(nh, "useEffectEvent");
var N_ = Object.defineProperty, Iu = (a, o) => N_(a, "name", { value: o, configurable: !0 }), j_ = Fl[" useInsertionEffect ".trim().toString()] || kt;
function lh({
  prop: a,
  defaultProp: o,
  onChange: r = /* @__PURE__ */ Iu(() => {
  }, "onChange"),
  caller: c
}) {
  const [s, d, m] = ah({
    defaultProp: o,
    onChange: r
  }), p = a !== void 0, v = p ? a : s, S = w.useCallback(
    (b) => {
      var h;
      if (p) {
        const _ = uh(b) ? b(a) : b;
        _ !== a && ((h = m.current) == null || h.call(m, _));
      } else
        d(b);
    },
    [p, a, d, m]
  );
  return [v, S];
}
Iu(lh, "useControllableState");
function ah({
  defaultProp: a,
  onChange: o
}) {
  const [r, c] = w.useState(a), s = w.useRef(r), d = w.useRef(o);
  return j_(() => {
    d.current = o;
  }, [o]), w.useEffect(() => {
    var m;
    s.current !== r && ((m = d.current) == null || m.call(d, r), s.current = r);
  }, [r, s]), [r, c, d];
}
Iu(ah, "useUncontrolledState");
function uh(a) {
  return typeof a == "function";
}
Iu(uh, "isFunction");
var yv = Symbol("RADIX:SYNC_STATE");
function U_(a, o, r, c) {
  const { prop: s, defaultProp: d, onChange: m, caller: p } = o, v = s !== void 0, S = nh(m), b = [{ ...r, state: d }];
  c && b.push(c);
  const [h, _] = w.useReducer(
    (L, B) => {
      if (B.type === yv)
        return { ...L, state: B.state };
      const $ = a(L, B);
      return v && !Object.is($.state, L.state) && S($.state), $;
    },
    ...b
  ), O = h.state, N = w.useRef(O);
  w.useEffect(() => {
    N.current !== O && (N.current = O, v || S(O));
  }, [O, N, v]);
  const j = w.useMemo(() => s !== void 0 ? { ...h, state: s } : h, [h, s]);
  return w.useEffect(() => {
    v && !Object.is(s, h.state) && _({ type: yv, state: s });
  }, [s, h.state, v]), [j, _];
}
Iu(U_, "useControllableStateReducer");
var ih = Uv(), H_ = Object.defineProperty, oh = (a, o) => H_(a, "name", { value: o, configurable: !0 });
function V_(a) {
  return !(!a || {}.toString.call(a) !== "[object Function]");
}
oh(V_, "isFunction");
function rh(a) {
  return typeof a == "object" && a !== null && "then" in a;
}
oh(rh, "isPromiseLike");
var L_ = Object.defineProperty, ch = (a, o) => L_(a, "name", { value: o, configurable: !0 }), Sv = Fl[" use ".trim().toString()], B_ = Symbol.for("react.lazy");
function Sf(a) {
  return a != null && typeof a == "object" && "$$typeof" in a && a.$$typeof === B_ && "_payload" in a && rh(a._payload);
}
ch(Sf, "isLazyComponent");
function sh(a) {
  let o = a;
  for (; Sf(o) && typeof Sv == "function"; )
    o = Sv(o._payload);
  return o;
}
ch(sh, "useUnwrappedLazy");
var G_ = Object.defineProperty, hn = (a, o) => G_(a, "name", { value: o, configurable: !0 }), _v = Fl[" use ".trim().toString()];
// @__NO_SIDE_EFFECTS__
function _f(a) {
  const o = w.forwardRef((r, c) => {
    let { children: s, ...d } = r, m = null, p = !1;
    const v = [];
    s = sh(s), w.Children.forEach(s, (_) => {
      var O;
      if (mh(_)) {
        p = !0;
        const N = _;
        let j = "child" in N.props ? N.props.child : N.props.children;
        for (; Sf(j) && typeof _v == "function"; )
          j = _v(j._payload);
        m = Y_(N, j), v.push((O = m == null ? void 0 : m.props) == null ? void 0 : O.children);
      } else
        v.push(_);
    }), m ? m = w.cloneElement(m, void 0, v) : (
      // A `Slottable` was found but it didn't resolve to a single element (e.g.
      // it wrapped multiple elements, text, or a render-prop `child` that
      // wasn't an element). Don't fall back to treating the `Slottable` wrapper
      // itself as the slot target — throw a descriptive error below instead.
      !p && w.Children.count(s) === 1 && w.isValidElement(s) && (m = s)
    );
    const S = m ? gh(m) : void 0, b = Fa(c, S);
    if (!m) {
      if (s || s === 0)
        throw new Error(
          p ? Q_(a) : X_(a)
        );
      return s;
    }
    const h = dh(d, m.props ?? {});
    return m.type !== w.Fragment && (h.ref = c ? b : S), w.cloneElement(m, h);
  });
  return o.displayName = `${a}.Slot`, o;
}
hn(_f, "createSlot");
var fh = Symbol.for("radix.slottable");
// @__NO_SIDE_EFFECTS__
function q_(a) {
  const o = /* @__PURE__ */ hn((r) => "child" in r ? r.children(r.child) : r.children, "Slottable");
  return o.displayName = `${a}.Slottable`, o.__radixId = fh, o;
}
hn(q_, "createSlottable");
var Y_ = /* @__PURE__ */ hn((a, o) => "child" in a.props ? w.isValidElement(o) ? w.cloneElement(o, void 0, a.props.children(o.props.children)) : null : w.isValidElement(o) ? o : null, "getSlottableElementFromSlottable");
function dh(a, o) {
  const r = { ...o };
  for (const c in o) {
    const s = a[c], d = o[c];
    /^on[A-Z]/.test(c) ? s && d ? r[c] = (...p) => {
      const v = d(...p);
      return s(...p), v;
    } : s && (r[c] = s) : c === "style" ? r[c] = { ...s, ...d } : c === "className" ? r[c] = [s, d].filter(Boolean).join(" ") : c === "aria-describedby" && (r[c] = ph(d, s));
  }
  return { ...a, ...r };
}
hn(dh, "mergeProps");
function gh(a) {
  var c, s;
  let o = (c = Object.getOwnPropertyDescriptor(a.props, "ref")) == null ? void 0 : c.get, r = o && "isReactWarning" in o && o.isReactWarning;
  return r ? a.ref : (o = (s = Object.getOwnPropertyDescriptor(a, "ref")) == null ? void 0 : s.get, r = o && "isReactWarning" in o && o.isReactWarning, r ? a.props.ref : a.props.ref || a.ref);
}
hn(gh, "getElementRef");
function mh(a) {
  return w.isValidElement(a) && typeof a.type == "function" && "__radixId" in a.type && a.type.__radixId === fh;
}
hn(mh, "isSlottable");
function ph(...a) {
  const o = /* @__PURE__ */ new Set();
  for (const r of a)
    if (typeof r == "string")
      for (const c of String(r).trim().split(/\s+/))
        c && o.add(c);
  return o.size > 0 ? Array.from(o).join(" ") : void 0;
}
hn(ph, "concatAriaDescribedby");
var X_ = /* @__PURE__ */ hn((a) => `${a} failed to slot onto its children. Expected a single React element child or \`Slottable\`.`, "createSlotError"), Q_ = /* @__PURE__ */ hn((a) => `${a} failed to slot onto its \`Slottable\`. Expected \`Slottable\` to receive a single React element child.`, "createSlottableError"), F_ = Object.defineProperty, Z_ = (a, o) => F_(a, "name", { value: o, configurable: !0 }), K_ = [
  "a",
  "button",
  "div",
  "form",
  "h2",
  "h3",
  "img",
  "input",
  "label",
  "li",
  "nav",
  "ol",
  "p",
  "select",
  "span",
  "svg",
  "ul"
], Zl = K_.reduce((a, o) => {
  const r = /* @__PURE__ */ _f(`Primitive.${o}`), c = w.forwardRef((s, d) => {
    const { asChild: m, ...p } = s, v = m ? r : o;
    return typeof window < "u" && (window[Symbol.for("radix-ui")] = !0), /* @__PURE__ */ E.jsx(v, { ...p, ref: d });
  });
  return c.displayName = `Primitive.${o}`, { ...a, [o]: c };
}, {});
function vh(a, o) {
  a && ih.flushSync(() => a.dispatchEvent(o));
}
Z_(vh, "dispatchDiscreteCustomEvent");
var $_ = Object.defineProperty, I_ = (a, o) => $_(a, "name", { value: o, configurable: !0 }), bv = Fl[" useInsertionEffect ".trim().toString()];
function Xa(a) {
  const o = w.useRef(a);
  return typeof bv == "function" ? bv(() => {
    o.current = a;
  }) : kt(() => {
    o.current = a;
  }), w.useMemo(() => ((...r) => {
    var c;
    return (c = o.current) == null ? void 0 : c.call(o, ...r);
  }), []);
}
I_(Xa, "useCallbackRef");
var J_ = Object.defineProperty, $e = (a, o) => J_(a, "name", { value: o, configurable: !0 }), ef = "dismissableLayer.update", P_ = "dismissableLayer.pointerDownOutside", k_ = "dismissableLayer.focusOutside", Cv, hh = w.createContext({
  layers: /* @__PURE__ */ new Set(),
  layersWithOutsidePointerEventsDisabled: /* @__PURE__ */ new Set(),
  branches: /* @__PURE__ */ new Set(),
  // Outside elements that belong to a layer's own dismiss affordance (eg, a
  // dialog overlay). Pressing them should dismiss the layer regardless of
  // whether or not they stop propagation.
  //
  // See https://github.com/radix-ui/primitives/issues/3346
  dismissableSurfaces: /* @__PURE__ */ new Set()
}), W_ = /* @__PURE__ */ w.forwardRef(
  // blank line to reduce diff noise
  /* @__PURE__ */ $e(function(o, r) {
    const {
      disableOutsidePointerEvents: c = !1,
      deferPointerDownOutside: s = !1,
      onEscapeKeyDown: d,
      onPointerDownOutside: m,
      onFocusOutside: p,
      onInteractOutside: v,
      onDismiss: S,
      ...b
    } = o, h = w.useContext(hh), [_, O] = w.useState(null), N = (_ == null ? void 0 : _.ownerDocument) ?? (globalThis == null ? void 0 : globalThis.document), [, j] = w.useState({}), L = Fa(r, O), B = Array.from(h.layers), [$] = [
      ...h.layersWithOutsidePointerEventsDisabled
    ].slice(-1), Q = $ ? B.indexOf($) : -1, te = _ ? B.indexOf(_) : -1, V = h.layersWithOutsidePointerEventsDisabled.size > 0 || c, X = te >= Q, q = w.useRef(!1), F = Sh(
      (se) => {
        m == null || m(se), v == null || v(se), se.defaultPrevented || S == null || S();
      },
      {
        ownerDocument: N,
        deferPointerDownOutside: s,
        isDeferredPointerDownOutsideRef: q,
        dismissableSurfaces: h.dismissableSurfaces,
        shouldHandlePointerDownOutside: w.useCallback(
          (se) => {
            if (!(se instanceof Node))
              return !1;
            const At = [...h.branches].some(
              (Wt) => Wt.contains(se)
            );
            return X && !At;
          },
          [h.branches, X]
        )
      }
    ), P = _h((se) => {
      if (s && q.current)
        return;
      const At = se.target;
      [...h.branches].some((qe) => qe.contains(At)) || (p == null || p(se), v == null || v(se), se.defaultPrevented || S == null || S());
    }, N), ce = _ ? te === B.length - 1 : !1, _e = Xa((se) => {
      se.key === "Escape" && (se.isComposing || se.keyCode === 229 || (d == null || d(se), !se.defaultPrevented && S && (se.preventDefault(), S())));
    });
    return w.useEffect(() => {
      if (ce)
        return N.addEventListener("keydown", _e, { capture: !0 }), () => N.removeEventListener("keydown", _e, { capture: !0 });
    }, [N, ce, _e]), w.useEffect(() => {
      if (_)
        return c && (h.layersWithOutsidePointerEventsDisabled.size === 0 && (Cv = N.body.style.pointerEvents, N.body.style.pointerEvents = "none"), h.layersWithOutsidePointerEventsDisabled.add(_)), h.layers.add(_), tf(), () => {
          c && (h.layersWithOutsidePointerEventsDisabled.delete(_), h.layersWithOutsidePointerEventsDisabled.size === 0 && (N.body.style.pointerEvents = Cv));
        };
    }, [_, N, c, h]), w.useEffect(() => () => {
      _ && (h.layers.delete(_), h.layersWithOutsidePointerEventsDisabled.delete(_), tf());
    }, [_, h]), w.useEffect(() => {
      const se = /* @__PURE__ */ $e(() => j({}), "handleUpdate");
      return document.addEventListener(ef, se), () => document.removeEventListener(ef, se);
    }, []), /* @__PURE__ */ E.jsx(
      Zl.div,
      {
        ...b,
        ref: L,
        style: {
          pointerEvents: V ? X ? "auto" : "none" : void 0,
          ...o.style
        },
        onFocusCapture: yl(o.onFocusCapture, P.onFocusCapture),
        onBlurCapture: yl(o.onBlurCapture, P.onBlurCapture),
        onPointerDownCapture: yl(
          o.onPointerDownCapture,
          F.onPointerDownCapture
        )
      }
    );
  }, "DismissableLayer")
), Ev = /* @__PURE__ */ $e(() => {
}, "NOOP_CLICK_LISTENER_FOR_IOS_SAFARI_TAPS");
function yh() {
  const a = w.useContext(hh), [o, r] = w.useState(null);
  return w.useEffect(() => {
    if (o)
      return a.dismissableSurfaces.add(o), o.addEventListener("click", Ev), () => {
        a.dismissableSurfaces.delete(o), o.removeEventListener("click", Ev);
      };
  }, [o, a.dismissableSurfaces]), r;
}
$e(yh, "useDismissableLayerSurface");
var eb = /* @__PURE__ */ $e(() => !0, "IS_TRUE");
function Sh(a, o) {
  const {
    ownerDocument: r = globalThis == null ? void 0 : globalThis.document,
    deferPointerDownOutside: c = !1,
    isDeferredPointerDownOutsideRef: s,
    dismissableSurfaces: d,
    shouldHandlePointerDownOutside: m = eb
  } = o, p = Xa(a), v = w.useRef(!1), S = w.useRef(!1), b = w.useRef(/* @__PURE__ */ new Map()), h = w.useRef((_) => {
  });
  return w.useEffect(() => {
    let _ = !0;
    const O = /* @__PURE__ */ new Set();
    function N() {
      S.current = !1, s.current = !1, b.current.clear();
    }
    $e(N, "resetOutsideInteraction");
    function j() {
      return Array.from(b.current.values()).some(Boolean);
    }
    $e(j, "isOutsideInteractionIntercepted");
    function L(V) {
      if (!S.current)
        return;
      const X = V.target;
      if (X instanceof Node && [...d].some((F) => F.contains(X)) || b.current.set(V.type, !0), V.type === "click") {
        const F = window.setTimeout(() => {
          O.delete(F), S.current && h.current(V);
        }, 0);
        O.add(F);
      }
    }
    $e(L, "handleInteractionCapture");
    function B(V) {
      S.current && b.current.set(V.type, !1);
    }
    $e(B, "handleInteractionBubble");
    const $ = /* @__PURE__ */ $e((V) => {
      if (V.target && !v.current) {
        let X = function() {
          r.removeEventListener("click", h.current);
          const F = j();
          N(), F || bf(
            P_,
            p,
            q,
            { discrete: !0 }
          );
        };
        if ($e(X, "handleAndDispatchPointerDownOutsideEvent"), !m(V.target)) {
          r.removeEventListener("click", h.current), N(), v.current = !1;
          return;
        }
        const q = { originalEvent: V };
        S.current = !0, s.current = c && V.button === 0, b.current.clear(), !c || V.button !== 0 ? X() : (r.removeEventListener("click", h.current), h.current = (F) => {
          if (F.isTrusted) {
            X();
            return;
          }
          queueMicrotask(() => {
            _ && S.current && X();
          });
        }, r.addEventListener("click", h.current, { once: !0 }));
      } else
        r.removeEventListener("click", h.current), N();
      v.current = !1;
    }, "handlePointerDown"), Q = [
      "pointerup",
      "mousedown",
      "mouseup",
      "touchstart",
      "touchend",
      "click"
    ];
    for (const V of Q)
      r.addEventListener(V, L, !0), r.addEventListener(V, B);
    const te = window.setTimeout(() => {
      O.delete(te), r.addEventListener("pointerdown", $);
    }, 0);
    return O.add(te), () => {
      _ = !1, N();
      for (const V of O)
        window.clearTimeout(V);
      r.removeEventListener("pointerdown", $), r.removeEventListener("click", h.current);
      for (const V of Q)
        r.removeEventListener(V, L, !0), r.removeEventListener(V, B);
    };
  }, [
    r,
    p,
    c,
    s,
    d,
    m
  ]), {
    // ensures we check React component tree (not just DOM tree)
    onPointerDownCapture: /* @__PURE__ */ $e(() => v.current = !0, "onPointerDownCapture")
  };
}
$e(Sh, "usePointerDownOutside");
function _h(a, o = globalThis == null ? void 0 : globalThis.document) {
  const r = Xa(a), c = w.useRef(!1);
  return w.useEffect(() => {
    const s = /* @__PURE__ */ $e((d) => {
      d.target && !c.current && bf(k_, r, { originalEvent: d }, {
        discrete: !1
      });
    }, "handleFocus");
    return o.addEventListener("focusin", s), () => o.removeEventListener("focusin", s);
  }, [o, r]), {
    onFocusCapture: /* @__PURE__ */ $e(() => c.current = !0, "onFocusCapture"),
    onBlurCapture: /* @__PURE__ */ $e(() => c.current = !1, "onBlurCapture")
  };
}
$e(_h, "useFocusOutside");
function tf() {
  const a = new CustomEvent(ef);
  document.dispatchEvent(a);
}
$e(tf, "dispatchUpdate");
function bf(a, o, r, { discrete: c }) {
  const s = r.originalEvent.target, d = new CustomEvent(a, { bubbles: !1, cancelable: !0, detail: r });
  o && s.addEventListener(a, o, { once: !0 }), c ? vh(s, d) : s.dispatchEvent(d);
}
$e(bf, "handleAndDispatchCustomEvent");
var tb = Object.defineProperty, Ze = (a, o) => tb(a, "name", { value: o, configurable: !0 }), Ls = "focusScope.autoFocusOnMount", Bs = "focusScope.autoFocusOnUnmount", xv = { bubbles: !1, cancelable: !0 }, nb = /* @__PURE__ */ w.forwardRef(
  /* @__PURE__ */ Ze(function(o, r) {
    const {
      loop: c = !1,
      trapped: s = !1,
      branches: d,
      onMountAutoFocus: m,
      onUnmountAutoFocus: p,
      ...v
    } = o, [S, b] = w.useState(null), h = Xa(m), _ = Xa(p), O = w.useRef(null), N = Fa(r, b), j = w.useRef(d);
    w.useEffect(() => {
      j.current = d;
    });
    const L = w.useCallback(
      (Q) => {
        if (!Q)
          return !1;
        if (S != null && S.contains(Q))
          return !0;
        const te = j.current;
        return te ? te.some((V) => V.contains(Q)) : !1;
      },
      [S]
    ), B = w.useRef({
      paused: !1,
      pause() {
        this.paused = !0;
      },
      resume() {
        this.paused = !1;
      }
    }).current;
    w.useEffect(() => {
      if (!s)
        return;
      function Q(q) {
        if (B.paused || !S)
          return;
        const F = q.target;
        L(F) ? O.current = F : Vn(O.current, { select: !0 });
      }
      Ze(Q, "handleFocusIn");
      function te(q) {
        if (B.paused || !S)
          return;
        const F = q.relatedTarget;
        F !== null && (L(F) || Vn(O.current, { select: !0 }));
      }
      Ze(te, "handleFocusOut");
      function V(q) {
        if (document.activeElement === document.body && !L(O.current)) {
          for (const P of q)
            if (P.removedNodes.length > 0) {
              Vn(S);
              return;
            }
        }
      }
      Ze(V, "handleMutations"), document.addEventListener("focusin", Q), document.addEventListener("focusout", te);
      const X = new MutationObserver(V);
      return S && X.observe(S, { childList: !0, subtree: !0 }), () => {
        document.removeEventListener("focusin", Q), document.removeEventListener("focusout", te), X.disconnect();
      };
    }, [s, S, B.paused, L]), w.useEffect(() => {
      if (S) {
        Rv.add(B);
        const Q = document.activeElement;
        if (!S.contains(Q)) {
          const V = new CustomEvent(Ls, xv);
          S.addEventListener(Ls, h), S.dispatchEvent(V), V.defaultPrevented || (xh(wh(Cf(S)), { select: !0 }), document.activeElement === Q && Vn(S));
        }
        return () => {
          S.removeEventListener(Ls, h);
          const V = S.ownerDocument, X = CustomEvent;
          setTimeout(() => {
            const q = new X(Bs, xv);
            S.addEventListener(Bs, _), S.dispatchEvent(q), q.defaultPrevented || Vn(Q ?? V.body, { select: !0 }), S.removeEventListener(Bs, _), Rv.remove(B);
          }, 0);
        };
      }
    }, [S, h, _, B]);
    const $ = w.useCallback(
      (Q) => {
        if (!c && !s || B.paused || Q.nativeEvent.isComposing || Q.keyCode === 229)
          return;
        const te = Q.key === "Tab" && !Q.altKey && !Q.ctrlKey && !Q.metaKey, V = document.activeElement;
        if (te && V) {
          const X = Q.currentTarget, [q, F] = Rh(X);
          q && F ? !Q.shiftKey && V === F ? (Q.preventDefault(), c && Vn(q, { select: !0 })) : Q.shiftKey && V === q && (Q.preventDefault(), c && Vn(F, { select: !0 })) : V === X && Q.preventDefault();
        }
      },
      [c, s, B.paused]
    );
    return /* @__PURE__ */ E.jsx(Zl.div, { tabIndex: -1, ...v, ref: N, onKeyDown: $ });
  }, "FocusScope")
), bh = w.createContext(null);
function Ch({ registry: a, children: o }) {
  return a ? /* @__PURE__ */ E.jsx(bh.Provider, { value: a, children: o }) : o;
}
Ze(Ch, "FocusScopeBranchProvider");
function Eh() {
  const [a, o] = w.useState([]), r = w.useMemo(
    () => ({
      add: /* @__PURE__ */ Ze((c) => o((s) => s.includes(c) ? s : [...s, c]), "add"),
      remove: /* @__PURE__ */ Ze((c) => o((s) => s.filter((d) => d !== c)), "remove")
    }),
    []
  );
  return { nodes: a, registry: r };
}
Ze(Eh, "useFocusScopeBranchRegistry");
function lb(a) {
  const o = w.useContext(bh);
  w.useEffect(() => {
    if (!(!a || !o))
      return o.add(a), () => o.remove(a);
  }, [a, o]);
}
Ze(lb, "useFocusScopeBranch");
function xh(a, { select: o = !1 } = {}) {
  const r = document.activeElement;
  for (const c of a)
    if (Vn(c, { select: o }), document.activeElement !== r) return;
}
Ze(xh, "focusFirst");
function Rh(a) {
  const o = Cf(a), r = nf(o, a), c = nf(o.reverse(), a);
  return [r, c];
}
Ze(Rh, "getTabbableEdges");
function Cf(a) {
  const o = [], c = a.ownerDocument.createTreeWalker(a, NodeFilter.SHOW_ELEMENT, {
    acceptNode: /* @__PURE__ */ Ze((s) => {
      const d = s.tagName === "INPUT" && s.type === "hidden";
      return s.disabled || s.hidden || d ? NodeFilter.FILTER_SKIP : s.tabIndex >= 0 ? NodeFilter.FILTER_ACCEPT : NodeFilter.FILTER_SKIP;
    }, "acceptNode")
  });
  for (; c.nextNode(); )
    o.push(c.currentNode);
  return o;
}
Ze(Cf, "getTabbableCandidates");
function nf(a, o) {
  const r = typeof o.checkVisibility == "function" && o.checkVisibility({ checkVisibilityCSS: !0 });
  for (const c of a)
    if (!(r ? !c.checkVisibility({ checkVisibilityCSS: !0 }) : Th(c, { upTo: o })))
      return c;
}
Ze(nf, "findVisible");
function Th(a, { upTo: o }) {
  if (getComputedStyle(a).visibility === "hidden") return !0;
  for (; a; ) {
    if (o !== void 0 && a === o) return !1;
    if (getComputedStyle(a).display === "none") return !0;
    a = a.parentElement;
  }
  return !1;
}
Ze(Th, "isHidden");
function Dh(a) {
  return a.tagName === "INPUT" && typeof a.select == "function";
}
Ze(Dh, "isSelectableInput");
function Vn(a, { select: o = !1 } = {}) {
  if (a && a.focus) {
    const c = (a.ownerDocument ?? document).activeElement;
    a.focus({ preventScroll: !0 }), a !== c && Dh(a) && o && a.select();
  }
}
Ze(Vn, "focus");
var Rv = Oh();
function Oh() {
  let a = [];
  return {
    add(o) {
      const r = a[0];
      o !== r && (r == null || r.pause()), a = lf(a, o), a.unshift(o);
    },
    remove(o) {
      var r;
      a = lf(a, o), (r = a[0]) == null || r.resume();
    }
  };
}
Ze(Oh, "createFocusScopesStack");
function lf(a, o) {
  const r = [...a], c = r.indexOf(o);
  return c !== -1 && r.splice(c, 1), r;
}
Ze(lf, "arrayRemove");
function wh(a) {
  return a.filter((o) => o.tagName !== "A");
}
Ze(wh, "removeLinks");
var ab = Object.defineProperty, ub = (a, o) => ab(a, "name", { value: o, configurable: !0 }), ib = /* @__PURE__ */ w.forwardRef(
  /* @__PURE__ */ ub(function(o, r) {
    var v;
    const { container: c, ...s } = o, [d, m] = w.useState(!1);
    kt(() => m(!0), []);
    const p = c || d && ((v = globalThis == null ? void 0 : globalThis.document) == null ? void 0 : v.body);
    return p ? ih.createPortal(/* @__PURE__ */ E.jsx(Zl.div, { ...s, ref: r }), p) : null;
  }, "Portal")
), ob = Object.defineProperty, Bn = (a, o) => ob(a, "name", { value: o, configurable: !0 });
function zh(a, o) {
  return w.useReducer((r, c) => o[r][c] ?? r, a);
}
Bn(zh, "useStateMachine");
var Ef = /* @__PURE__ */ Bn((a) => {
  const { present: o, children: r } = a, c = Mh(o), s = typeof r == "function" ? r({ present: c.isPresent }) : w.Children.only(r), d = Ah(c.ref, Nh(s));
  return typeof r == "function" || c.isPresent ? w.cloneElement(s, { ref: d }) : null;
}, "Presence");
function Mh(a) {
  const [o, r] = w.useState(), c = w.useRef(null), s = w.useRef(a), d = w.useRef("none"), m = w.useRef(void 0), p = a ? "mounted" : "unmounted", [v, S] = zh(p, {
    mounted: {
      UNMOUNT: "unmounted",
      ANIMATION_OUT: "unmountSuspended"
    },
    unmountSuspended: {
      MOUNT: "mounted",
      ANIMATION_END: "unmounted"
    },
    unmounted: {
      MOUNT: "mounted"
    }
  });
  return w.useEffect(() => {
    v === "mounted" ? (d.current = m.current ?? Ga(c.current), m.current = void 0) : d.current = "none";
  }, [v]), kt(() => {
    const b = c.current, h = s.current;
    if (h !== a) {
      const O = d.current, N = Ga(b);
      a ? (m.current = N, S("MOUNT")) : N === "none" || (b == null ? void 0 : b.display) === "none" ? S("UNMOUNT") : S(h && O !== N ? "ANIMATION_OUT" : "UNMOUNT"), s.current = a;
    }
  }, [a, S]), kt(() => {
    if (o) {
      let b;
      const h = o.ownerDocument.defaultView ?? window, _ = /* @__PURE__ */ Bn((N) => {
        const L = Ga(c.current).includes(CSS.escape(N.animationName));
        if (N.target === o && L && (S("ANIMATION_END"), !s.current)) {
          const B = o.style.animationFillMode;
          o.style.animationFillMode = "forwards", b = h.setTimeout(() => {
            o.style.animationFillMode === "forwards" && (o.style.animationFillMode = B);
          });
        }
      }, "handleAnimationEnd"), O = /* @__PURE__ */ Bn((N) => {
        N.target === o && (d.current = Ga(c.current));
      }, "handleAnimationStart");
      return o.addEventListener("animationstart", O), o.addEventListener("animationcancel", _), o.addEventListener("animationend", _), () => {
        h.clearTimeout(b), o.removeEventListener("animationstart", O), o.removeEventListener("animationcancel", _), o.removeEventListener("animationend", _);
      };
    } else
      S("ANIMATION_END");
  }, [o, S]), {
    isPresent: ["mounted", "unmountSuspended"].includes(v),
    ref: w.useCallback((b) => {
      if (b) {
        const h = getComputedStyle(b);
        c.current = h, m.current = Ga(h);
      } else
        c.current = null;
      r(b);
    }, [])
  };
}
Bn(Mh, "usePresence");
function af(a, o) {
  if (typeof a == "function")
    return a(o);
  a != null && (a.current = o);
}
Bn(af, "setRef");
function Ah(...a) {
  const o = w.useRef(a);
  return o.current = a, w.useCallback((r) => {
    const c = o.current;
    let s = !1;
    const d = c.map((m) => {
      const p = af(m, r);
      return !s && typeof p == "function" && (s = !0), p;
    });
    if (s)
      return () => {
        for (let m = 0; m < d.length; m++) {
          const p = d[m];
          typeof p == "function" ? p() : af(c[m], null);
        }
      };
  }, []);
}
Bn(Ah, "useStableComposedRefs");
function Ga(a) {
  return (a == null ? void 0 : a.animationName) || "none";
}
Bn(Ga, "getAnimationName");
function Nh(a) {
  var c, s;
  let o = (c = Object.getOwnPropertyDescriptor(a.props, "ref")) == null ? void 0 : c.get, r = o && "isReactWarning" in o && o.isReactWarning;
  return r ? a.ref : (o = (s = Object.getOwnPropertyDescriptor(a, "ref")) == null ? void 0 : s.get, r = o && "isReactWarning" in o && o.isReactWarning, r ? a.props.ref : a.props.ref || a.ref);
}
Bn(Nh, "getElementRef");
var rb = Object.defineProperty, xf = (a, o) => rb(a, "name", { value: o, configurable: !0 }), zo = 0, mn = null;
function cb(a) {
  return Rf(), a.children;
}
xf(cb, "FocusGuards");
function Rf() {
  w.useEffect(() => {
    mn || (mn = { start: uf(), end: uf() });
    const { start: a, end: o } = mn;
    return document.body.firstElementChild !== a && document.body.insertAdjacentElement("afterbegin", a), document.body.lastElementChild !== o && document.body.insertAdjacentElement("beforeend", o), zo++, () => {
      zo === 1 && (mn == null || mn.start.remove(), mn == null || mn.end.remove(), mn = null), zo = Math.max(0, zo - 1);
    };
  }, []);
}
xf(Rf, "useFocusGuards");
function uf() {
  const a = document.createElement("span");
  return a.setAttribute("data-radix-focus-guard", ""), a.tabIndex = 0, a.style.outline = "none", a.style.opacity = "0", a.style.position = "fixed", a.style.pointerEvents = "none", a;
}
xf(uf, "createFocusGuard");
var vn = function() {
  return vn = Object.assign || function(o) {
    for (var r, c = 1, s = arguments.length; c < s; c++) {
      r = arguments[c];
      for (var d in r) Object.prototype.hasOwnProperty.call(r, d) && (o[d] = r[d]);
    }
    return o;
  }, vn.apply(this, arguments);
};
function jh(a, o) {
  var r = {};
  for (var c in a) Object.prototype.hasOwnProperty.call(a, c) && o.indexOf(c) < 0 && (r[c] = a[c]);
  if (a != null && typeof Object.getOwnPropertySymbols == "function")
    for (var s = 0, c = Object.getOwnPropertySymbols(a); s < c.length; s++)
      o.indexOf(c[s]) < 0 && Object.prototype.propertyIsEnumerable.call(a, c[s]) && (r[c[s]] = a[c[s]]);
  return r;
}
function sb(a, o, r) {
  if (r || arguments.length === 2) for (var c = 0, s = o.length, d; c < s; c++)
    (d || !(c in o)) && (d || (d = Array.prototype.slice.call(o, 0, c)), d[c] = o[c]);
  return a.concat(d || Array.prototype.slice.call(o));
}
var jo = "right-scroll-bar-position", Uo = "width-before-scroll-bar", fb = "with-scroll-bars-hidden", db = "--removed-body-scroll-bar-size";
function Gs(a, o) {
  return typeof a == "function" ? a(o) : a && (a.current = o), a;
}
function gb(a, o) {
  var r = w.useState(function() {
    return {
      // value
      value: a,
      // last callback
      callback: o,
      // "memoized" public interface
      facade: {
        get current() {
          return r.value;
        },
        set current(c) {
          var s = r.value;
          s !== c && (r.value = c, r.callback(c, s));
        }
      }
    };
  })[0];
  return r.callback = o, r.facade;
}
var mb = typeof window < "u" ? w.useLayoutEffect : w.useEffect, Tv = /* @__PURE__ */ new WeakMap();
function pb(a, o) {
  var r = gb(null, function(c) {
    return a.forEach(function(s) {
      return Gs(s, c);
    });
  });
  return mb(function() {
    var c = Tv.get(r);
    if (c) {
      var s = new Set(c), d = new Set(a), m = r.current;
      s.forEach(function(p) {
        d.has(p) || Gs(p, null);
      }), d.forEach(function(p) {
        s.has(p) || Gs(p, m);
      });
    }
    Tv.set(r, a);
  }, [a]), r;
}
function vb(a) {
  return a;
}
function hb(a, o) {
  o === void 0 && (o = vb);
  var r = [], c = !1, s = {
    read: function() {
      if (c)
        throw new Error("Sidecar: could not `read` from an `assigned` medium. `read` could be used only with `useMedium`.");
      return r.length ? r[r.length - 1] : a;
    },
    useMedium: function(d) {
      var m = o(d, c);
      return r.push(m), function() {
        r = r.filter(function(p) {
          return p !== m;
        });
      };
    },
    assignSyncMedium: function(d) {
      for (c = !0; r.length; ) {
        var m = r;
        r = [], m.forEach(d);
      }
      r = {
        push: function(p) {
          return d(p);
        },
        filter: function() {
          return r;
        }
      };
    },
    assignMedium: function(d) {
      c = !0;
      var m = [];
      if (r.length) {
        var p = r;
        r = [], p.forEach(d), m = r;
      }
      var v = function() {
        var b = m;
        m = [], b.forEach(d);
      }, S = function() {
        return Promise.resolve().then(v);
      };
      S(), r = {
        push: function(b) {
          m.push(b), S();
        },
        filter: function(b) {
          return m = m.filter(b), r;
        }
      };
    }
  };
  return s;
}
function yb(a) {
  a === void 0 && (a = {});
  var o = hb(null);
  return o.options = vn({ async: !0, ssr: !1 }, a), o;
}
var Uh = function(a) {
  var o = a.sideCar, r = jh(a, ["sideCar"]);
  if (!o)
    throw new Error("Sidecar: please provide `sideCar` property to import the right car");
  var c = o.read();
  if (!c)
    throw new Error("Sidecar medium not found");
  return w.createElement(c, vn({}, r));
};
Uh.isSideCarExport = !0;
function Sb(a, o) {
  return a.useMedium(o), Uh;
}
var Hh = yb(), qs = function() {
}, qo = w.forwardRef(function(a, o) {
  var r = w.useRef(null), c = w.useState({
    onScrollCapture: qs,
    onWheelCapture: qs,
    onTouchMoveCapture: qs
  }), s = c[0], d = c[1], m = a.forwardProps, p = a.children, v = a.className, S = a.removeScrollBar, b = a.enabled, h = a.shards, _ = a.sideCar, O = a.noRelative, N = a.noIsolation, j = a.inert, L = a.allowPinchZoom, B = a.as, $ = B === void 0 ? "div" : B, Q = a.gapMode, te = jh(a, ["forwardProps", "children", "className", "removeScrollBar", "enabled", "shards", "sideCar", "noRelative", "noIsolation", "inert", "allowPinchZoom", "as", "gapMode"]), V = _, X = pb([r, o]), q = vn(vn({}, te), s);
  return w.createElement(
    w.Fragment,
    null,
    b && w.createElement(V, { sideCar: Hh, removeScrollBar: S, shards: h, noRelative: O, noIsolation: N, inert: j, setCallbacks: d, allowPinchZoom: !!L, lockRef: r, gapMode: Q }),
    m ? w.cloneElement(w.Children.only(p), vn(vn({}, q), { ref: X })) : w.createElement($, vn({}, q, { className: v, ref: X }), p)
  );
});
qo.defaultProps = {
  enabled: !0,
  removeScrollBar: !0,
  inert: !1
};
qo.classNames = {
  fullWidth: Uo,
  zeroRight: jo
};
var _b = function() {
  if (typeof __webpack_nonce__ < "u")
    return __webpack_nonce__;
};
function bb() {
  if (!document)
    return null;
  var a = document.createElement("style");
  a.type = "text/css";
  var o = _b();
  return o && a.setAttribute("nonce", o), a;
}
function Cb(a, o) {
  a.styleSheet ? a.styleSheet.cssText = o : a.appendChild(document.createTextNode(o));
}
function Eb(a) {
  var o = document.head || document.getElementsByTagName("head")[0];
  o.appendChild(a);
}
var xb = function() {
  var a = 0, o = null;
  return {
    add: function(r) {
      a == 0 && (o = bb()) && (Cb(o, r), Eb(o)), a++;
    },
    remove: function() {
      a--, !a && o && (o.parentNode && o.parentNode.removeChild(o), o = null);
    }
  };
}, Rb = function() {
  var a = xb();
  return function(o, r) {
    w.useEffect(function() {
      return a.add(o), function() {
        a.remove();
      };
    }, [o && r]);
  };
}, Vh = function() {
  var a = Rb(), o = function(r) {
    var c = r.styles, s = r.dynamic;
    return a(c, s), null;
  };
  return o;
}, Tb = {
  left: 0,
  top: 0,
  right: 0,
  gap: 0
}, Ys = function(a) {
  return parseInt(a || "", 10) || 0;
}, Db = function(a) {
  var o = window.getComputedStyle(document.body), r = o[a === "padding" ? "paddingLeft" : "marginLeft"], c = o[a === "padding" ? "paddingTop" : "marginTop"], s = o[a === "padding" ? "paddingRight" : "marginRight"];
  return [Ys(r), Ys(c), Ys(s)];
}, Ob = function(a) {
  if (a === void 0 && (a = "margin"), typeof window > "u")
    return Tb;
  var o = Db(a), r = document.documentElement.clientWidth, c = window.innerWidth;
  return {
    left: o[0],
    top: o[1],
    right: o[2],
    gap: Math.max(0, c - r + o[2] - o[0])
  };
}, wb = Vh(), Ya = "data-scroll-locked", zb = function(a, o, r, c) {
  var s = a.left, d = a.top, m = a.right, p = a.gap;
  return r === void 0 && (r = "margin"), `
  .`.concat(fb, ` {
   overflow: hidden `).concat(c, `;
   padding-right: `).concat(p, "px ").concat(c, `;
  }
  body[`).concat(Ya, `] {
    overflow: hidden `).concat(c, `;
    overscroll-behavior: contain;
    `).concat([
    o && "position: relative ".concat(c, ";"),
    r === "margin" && `
    padding-left: `.concat(s, `px;
    padding-top: `).concat(d, `px;
    padding-right: `).concat(m, `px;
    margin-left:0;
    margin-top:0;
    margin-right: `).concat(p, "px ").concat(c, `;
    `),
    r === "padding" && "padding-right: ".concat(p, "px ").concat(c, ";")
  ].filter(Boolean).join(""), `
  }
  
  .`).concat(jo, ` {
    right: `).concat(p, "px ").concat(c, `;
  }
  
  .`).concat(Uo, ` {
    margin-right: `).concat(p, "px ").concat(c, `;
  }
  
  .`).concat(jo, " .").concat(jo, ` {
    right: 0 `).concat(c, `;
  }
  
  .`).concat(Uo, " .").concat(Uo, ` {
    margin-right: 0 `).concat(c, `;
  }
  
  body[`).concat(Ya, `] {
    `).concat(db, ": ").concat(p, `px;
  }
`);
}, Dv = function() {
  var a = parseInt(document.body.getAttribute(Ya) || "0", 10);
  return isFinite(a) ? a : 0;
}, Mb = function() {
  w.useEffect(function() {
    return document.body.setAttribute(Ya, (Dv() + 1).toString()), function() {
      var a = Dv() - 1;
      a <= 0 ? document.body.removeAttribute(Ya) : document.body.setAttribute(Ya, a.toString());
    };
  }, []);
}, Ab = function(a) {
  var o = a.noRelative, r = a.noImportant, c = a.gapMode, s = c === void 0 ? "margin" : c;
  Mb();
  var d = w.useMemo(function() {
    return Ob(s);
  }, [s]);
  return w.createElement(wb, { styles: zb(d, !o, s, r ? "" : "!important") });
}, of = !1;
if (typeof window < "u")
  try {
    var Mo = Object.defineProperty({}, "passive", {
      get: function() {
        return of = !0, !0;
      }
    });
    window.addEventListener("test", Mo, Mo), window.removeEventListener("test", Mo, Mo);
  } catch {
    of = !1;
  }
var La = of ? { passive: !1 } : !1, Nb = function(a) {
  return a.tagName === "TEXTAREA";
}, Lh = function(a, o) {
  if (!(a instanceof Element))
    return !1;
  var r = window.getComputedStyle(a);
  return (
    // not-not-scrollable
    r[o] !== "hidden" && // contains scroll inside self
    !(r.overflowY === r.overflowX && !Nb(a) && r[o] === "visible")
  );
}, jb = function(a) {
  return Lh(a, "overflowY");
}, Ub = function(a) {
  return Lh(a, "overflowX");
}, Ov = function(a, o) {
  var r = o.ownerDocument, c = o;
  do {
    typeof ShadowRoot < "u" && c instanceof ShadowRoot && (c = c.host);
    var s = Bh(a, c);
    if (s) {
      var d = Gh(a, c), m = d[1], p = d[2];
      if (m > p)
        return !0;
    }
    c = c.parentNode;
  } while (c && c !== r.body);
  return !1;
}, Hb = function(a) {
  var o = a.scrollTop, r = a.scrollHeight, c = a.clientHeight;
  return [
    o,
    r,
    c
  ];
}, Vb = function(a) {
  var o = a.scrollLeft, r = a.scrollWidth, c = a.clientWidth;
  return [
    o,
    r,
    c
  ];
}, Bh = function(a, o) {
  return a === "v" ? jb(o) : Ub(o);
}, Gh = function(a, o) {
  return a === "v" ? Hb(o) : Vb(o);
}, Lb = function(a, o) {
  return a === "h" && o === "rtl" ? -1 : 1;
}, Bb = function(a, o, r, c, s) {
  var d = Lb(a, window.getComputedStyle(o).direction), m = d * c, p = r.target, v = o.contains(p), S = !1, b = m > 0, h = 0, _ = 0;
  do {
    if (!p)
      break;
    var O = Gh(a, p), N = O[0], j = O[1], L = O[2], B = j - L - d * N;
    (N || B) && Bh(a, p) && (h += B, _ += N);
    var $ = p.parentNode;
    p = $ && $.nodeType === Node.DOCUMENT_FRAGMENT_NODE ? $.host : $;
  } while (
    // portaled content
    !v && p !== document.body || // self content
    v && (o.contains(p) || o === p)
  );
  return (b && Math.abs(h) < 1 || !b && Math.abs(_) < 1) && (S = !0), S;
}, Ao = function(a) {
  return "changedTouches" in a ? [a.changedTouches[0].clientX, a.changedTouches[0].clientY] : [0, 0];
}, wv = function(a) {
  return [a.deltaX, a.deltaY];
}, zv = function(a) {
  return a && "current" in a ? a.current : a;
}, Gb = function(a, o) {
  return a[0] === o[0] && a[1] === o[1];
}, qb = function(a) {
  return `
  .block-interactivity-`.concat(a, ` {pointer-events: none;}
  .allow-interactivity-`).concat(a, ` {pointer-events: all;}
`);
}, Yb = 0, Ba = [];
function Xb(a) {
  var o = w.useRef([]), r = w.useRef([0, 0]), c = w.useRef(), s = w.useState(Yb++)[0], d = w.useState(Vh)[0], m = w.useRef(a);
  w.useEffect(function() {
    m.current = a;
  }, [a]), w.useEffect(function() {
    if (a.inert) {
      document.body.classList.add("block-interactivity-".concat(s));
      var j = sb([a.lockRef.current], (a.shards || []).map(zv), !0).filter(Boolean);
      return j.forEach(function(L) {
        return L.classList.add("allow-interactivity-".concat(s));
      }), function() {
        document.body.classList.remove("block-interactivity-".concat(s)), j.forEach(function(L) {
          return L.classList.remove("allow-interactivity-".concat(s));
        });
      };
    }
  }, [a.inert, a.lockRef.current, a.shards]);
  var p = w.useCallback(function(j, L) {
    if ("touches" in j && j.touches.length === 2 || j.type === "wheel" && j.ctrlKey)
      return !m.current.allowPinchZoom;
    var B = Ao(j), $ = r.current, Q = "deltaX" in j ? j.deltaX : $[0] - B[0], te = "deltaY" in j ? j.deltaY : $[1] - B[1], V, X = j.target, q = Math.abs(Q) > Math.abs(te) ? "h" : "v";
    if ("touches" in j && q === "h" && X.type === "range")
      return !1;
    var F = window.getSelection(), P = F && F.anchorNode, ce = P ? P === X || P.contains(X) : !1;
    if (ce)
      return !1;
    var _e = Ov(q, X);
    if (!_e)
      return !0;
    if (_e ? V = q : (V = q === "v" ? "h" : "v", _e = Ov(q, X)), !_e)
      return !1;
    if (!c.current && "changedTouches" in j && (Q || te) && (c.current = V), !V)
      return !0;
    var se = c.current || V;
    return Bb(se, L, j, se === "h" ? Q : te);
  }, []), v = w.useCallback(function(j) {
    var L = j;
    if (!(!Ba.length || Ba[Ba.length - 1] !== d)) {
      var B = "deltaY" in L ? wv(L) : Ao(L), $ = o.current.filter(function(V) {
        return V.name === L.type && (V.target === L.target || L.target === V.shadowParent) && Gb(V.delta, B);
      })[0];
      if ($ && $.should) {
        L.cancelable && L.preventDefault();
        return;
      }
      if (!$) {
        var Q = (m.current.shards || []).map(zv).filter(Boolean).filter(function(V) {
          return V.contains(L.target);
        }), te = Q.length > 0 ? p(L, Q[0]) : !m.current.noIsolation;
        te && L.cancelable && L.preventDefault();
      }
    }
  }, []), S = w.useCallback(function(j, L, B, $) {
    var Q = { name: j, delta: L, target: B, should: $, shadowParent: Qb(B) };
    o.current.push(Q), setTimeout(function() {
      o.current = o.current.filter(function(te) {
        return te !== Q;
      });
    }, 1);
  }, []), b = w.useCallback(function(j) {
    r.current = Ao(j), c.current = void 0;
  }, []), h = w.useCallback(function(j) {
    S(j.type, wv(j), j.target, p(j, a.lockRef.current));
  }, []), _ = w.useCallback(function(j) {
    S(j.type, Ao(j), j.target, p(j, a.lockRef.current));
  }, []);
  w.useEffect(function() {
    return Ba.push(d), a.setCallbacks({
      onScrollCapture: h,
      onWheelCapture: h,
      onTouchMoveCapture: _
    }), document.addEventListener("wheel", v, La), document.addEventListener("touchmove", v, La), document.addEventListener("touchstart", b, La), function() {
      Ba = Ba.filter(function(j) {
        return j !== d;
      }), document.removeEventListener("wheel", v, La), document.removeEventListener("touchmove", v, La), document.removeEventListener("touchstart", b, La);
    };
  }, []);
  var O = a.removeScrollBar, N = a.inert;
  return w.createElement(
    w.Fragment,
    null,
    N ? w.createElement(d, { styles: qb(s) }) : null,
    O ? w.createElement(Ab, { noRelative: a.noRelative, gapMode: a.gapMode }) : null
  );
}
function Qb(a) {
  for (var o = null; a !== null; )
    a instanceof ShadowRoot && (o = a.host, a = a.host), a = a.parentNode;
  return o;
}
const Fb = Sb(Hh, Xb);
var qh = w.forwardRef(function(a, o) {
  return w.createElement(qo, vn({}, a, { ref: o, sideCar: Fb }));
});
qh.classNames = qo.classNames;
var Zb = Object.defineProperty, Gn = (a, o) => Zb(a, "name", { value: o, configurable: !0 }), Xu = /* @__PURE__ */ new WeakMap(), No = /* @__PURE__ */ new WeakMap(), Xs = 0, Qs = /* @__PURE__ */ new Map(), Kb = /* @__PURE__ */ new Set([
  //
  "link",
  "meta",
  "noscript",
  "script",
  "style",
  "template"
]), $b = "[aria-live], [data-radix-aria-hidden-exclude]", rf = "radix-aria-hidden-exclude-mount", cf = "radix-aria-hidden-exclude-unmount";
function Ib(a) {
  a.dispatchEvent(new Event(rf, { bubbles: !0, composed: !0 }));
}
Gn(Ib, "notifyExcludedElementMounted");
function Jb(a) {
  a.dispatchEvent(
    new Event(cf, { bubbles: !0, composed: !0 })
  );
}
Gn(Jb, "notifyExcludedElementUnmounting");
function Tf(a) {
  return a && (a.host || Tf(a.parentNode));
}
Gn(Tf, "unwrapHost");
function Yh(a, o) {
  const r = /* @__PURE__ */ new Set();
  for (const c of o)
    if (a.contains(c))
      r.add(c);
    else {
      const s = Tf(c);
      s && a.contains(s) && r.add(s);
    }
  return r;
}
Gn(Yh, "correctTargets");
function Df(a, o, r, c) {
  const s = Yh(o, a), d = Qs.get(r) ?? /* @__PURE__ */ new WeakMap();
  Qs.set(r, d);
  const m = /* @__PURE__ */ new Set(), p = /* @__PURE__ */ new WeakSet(), v = new Set(s);
  for (const V of o.querySelectorAll($b))
    v.add(V);
  let S = /* @__PURE__ */ new Set(), b = /* @__PURE__ */ new Set(), h = !1;
  return _(o, v), Xs++, o.addEventListener(rf, B), o.addEventListener(cf, $), () => {
    h = !0, o.removeEventListener(rf, B), o.removeEventListener(cf, $);
    for (const V of m)
      N(V);
    Xs--, Xs || (Xu = /* @__PURE__ */ new WeakMap(), No = /* @__PURE__ */ new WeakMap(), Qs.clear());
  };
  function _(V, X) {
    S = /* @__PURE__ */ new Set(), b = new Set(v);
    for (const q of X)
      Q(q);
    te(V), S.clear(), b.clear();
  }
  function O(V) {
    const X = V.getAttribute(c), q = c === "inert" ? X !== null : X !== null && X !== "false", F = (Xu.get(V) || 0) + 1, P = (d.get(V) || 0) + 1;
    Xu.set(V, F), d.set(V, P), m.add(V), F === 1 && q && No.set(V, !0), P === 1 && V.setAttribute(r, "true"), q || V.setAttribute(c, "true");
  }
  function N(V) {
    const X = Xu.get(V) - 1, q = d.get(V) - 1;
    Xu.set(V, X), d.set(V, q), m.delete(V), X || (No.has(V) || V.removeAttribute(c), No.delete(V)), q || V.removeAttribute(r);
  }
  function j(V) {
    for (const X of v)
      if (V.contains(X))
        return !0;
    return !1;
  }
  function L(V) {
    for (const X of v)
      if (X.contains(V))
        return !0;
    return !1;
  }
  function B(V) {
    const X = V.target;
    let q = null, F = !1, P = X;
    for (; P && P !== o; ) {
      if (m.has(P)) {
        q = P;
        break;
      }
      p.has(P) && (F = !0), P = P.parentElement;
    }
    q ? (v.add(X), N(q), _(q, [X])) : F && v.add(X);
  }
  function $(V) {
    const X = V.target;
    if (!v.has(X))
      return;
    const q = [];
    let F = X.parentElement;
    for (; F && F !== o; )
      q.push(F), F = F.parentElement;
    queueMicrotask(() => {
      if (h || X.isConnected)
        return;
      v.delete(X);
      let P = null;
      for (const ce of q)
        if (ce.isConnected) {
          if (j(ce) || L(ce))
            break;
          p.has(ce) && (P = ce);
        }
      if (P) {
        for (const ce of m)
          P.contains(ce) && N(ce);
        O(P);
      }
    });
  }
  function Q(V) {
    !V || S.has(V) || (S.add(V), Q(V.parentNode));
  }
  function te(V) {
    if (!(!V || b.has(V))) {
      p.add(V);
      for (const X of V.children)
        if (!Kb.has(X.localName))
          if (S.has(X))
            te(X);
          else
            try {
              O(X);
            } catch {
            }
    }
  }
}
Gn(Df, "applyAttributeToOthers");
function Of(a, o, r = "data-aria-hidden") {
  return Df(a, o, r, "aria-hidden");
}
Gn(Of, "hideOthers");
function Xh(a, o, r = "data-inert-ed") {
  return Df(a, o, r, "inert");
}
Gn(Xh, "inertOthers");
function Qh() {
  return typeof HTMLElement < "u" && HTMLElement.prototype.hasOwnProperty("inert");
}
Gn(Qh, "supportsInert");
function Pb(a, o, r = "data-suppressed") {
  return (Qh() ? Xh : Of)(a, o, r);
}
Gn(Pb, "suppressOthers");
var kb = Object.defineProperty, St = (a, o) => kb(a, "name", { value: o, configurable: !0 }), wf = "Dialog", [Fh, AC] = /* @__PURE__ */ eh(wf), [Wb, yn] = Fh(wf), eC = /* @__PURE__ */ St((a) => {
  const {
    __scopeDialog: o,
    children: r,
    open: c,
    defaultOpen: s,
    onOpenChange: d,
    modal: m = !0
  } = a, p = w.useRef(null), v = w.useRef(null), { nodes: S, registry: b } = Eh(), [h, _] = lh({
    prop: c,
    defaultProp: s ?? !1,
    onChange: d,
    caller: wf
  }), O = Vo(), N = Vo(), [j, L] = w.useState(O), [B, $] = w.useState(N), [Q, te] = w.useState(() => /* @__PURE__ */ new Set()), [V, X] = w.useState(0);
  return /* @__PURE__ */ E.jsx(
    Wb,
    {
      scope: o,
      triggerRef: p,
      contentRef: v,
      contentId: B || N,
      setContentId: $,
      titleId: j || O,
      setTitleId: L,
      descriptionIds: Q,
      setDescriptionIds: te,
      titlePresent: V > 0,
      descriptionPresent: Q.size > 0,
      setTitleCount: X,
      open: h,
      onOpenChange: _,
      onOpenToggle: w.useCallback(() => _((q) => !q), [_]),
      modal: m,
      branchNodes: S,
      branchRegistry: b,
      children: r
    }
  );
}, "Dialog"), Zh = "DialogPortal", [tC, Kh] = Fh(Zh, {
  forceMount: void 0
}), nC = /* @__PURE__ */ St((a) => {
  const { __scopeDialog: o, forceMount: r, children: c, container: s } = a, d = yn(Zh, o);
  return /* @__PURE__ */ E.jsx(tC, { scope: o, forceMount: r, children: w.Children.map(c, (m) => /* @__PURE__ */ E.jsx(Ef, { present: r || d.open, children: /* @__PURE__ */ E.jsx(ib, { asChild: !0, container: s, children: m }) })) });
}, "DialogPortal"), sf = "DialogOverlay", lC = /* @__PURE__ */ w.forwardRef(
  /* @__PURE__ */ St(function(o, r) {
    const c = Kh(sf, o.__scopeDialog), { forceMount: s = c.forceMount, ...d } = o, m = yn(sf, o.__scopeDialog);
    return m.modal ? /* @__PURE__ */ E.jsx(Ef, { present: s || m.open, children: /* @__PURE__ */ E.jsx(uC, { ...d, ref: r }) }) : null;
  }, "DialogOverlay")
), aC = /* @__PURE__ */ _f("DialogOverlay.RemoveScroll"), uC = /* @__PURE__ */ w.forwardRef(
  // blank line to reduce diff noise
  /* @__PURE__ */ St(function(o, r) {
    const { __scopeDialog: c, ...s } = o, d = yn(sf, c), m = yh(), p = Fa(r, m);
    return (
      // Make sure `Content` is scrollable even when it doesn't live inside
      // `RemoveScroll` (eg. when `Overlay` and `Content` are siblings). Nested
      // layers are registered as branches and added as shards so they remain
      // scrollable too. See https://github.com/radix-ui/primitives/issues/3423
      /* @__PURE__ */ E.jsx(
        qh,
        {
          as: aC,
          allowPinchZoom: !0,
          shards: w.useMemo(
            () => [d.contentRef, ...d.branchNodes.map((v) => ({ current: v }))],
            [d.contentRef, d.branchNodes]
          ),
          children: /* @__PURE__ */ E.jsx(
            Zl.div,
            {
              "data-state": zf(d.open),
              ...s,
              ref: p,
              style: { pointerEvents: "auto", ...s.style }
            }
          )
        }
      )
    );
  }, "DialogOverlayImpl")
), Ku = "DialogContent", iC = /* @__PURE__ */ w.forwardRef(
  /* @__PURE__ */ St(function(o, r) {
    const c = Kh(Ku, o.__scopeDialog), { forceMount: s = c.forceMount, ...d } = o, m = yn(Ku, o.__scopeDialog);
    return /* @__PURE__ */ E.jsx(Ef, { present: s || m.open, children: m.modal ? /* @__PURE__ */ E.jsx(oC, { ...d, ref: r }) : /* @__PURE__ */ E.jsx(rC, { ...d, ref: r }) });
  }, "DialogContent")
), oC = /* @__PURE__ */ w.forwardRef(
  // blank line to reduce diff noise
  /* @__PURE__ */ St(function(o, r) {
    const c = yn(Ku, o.__scopeDialog), s = w.useRef(null), d = Fa(r, c.contentRef, s);
    return w.useEffect(() => {
      const m = s.current;
      if (m) {
        const p = m.ownerDocument;
        return Of(/* @__PURE__ */ new Set([m]), p.body);
      }
    }, []), /* @__PURE__ */ E.jsx(
      $h,
      {
        ...o,
        ref: d,
        trapFocus: c.open,
        disableOutsidePointerEvents: c.open,
        onCloseAutoFocus: yl(o.onCloseAutoFocus, (m) => {
          var p;
          m.preventDefault(), (p = c.triggerRef.current) == null || p.focus();
        }),
        onPointerDownOutside: yl(o.onPointerDownOutside, (m) => {
          const p = m.detail.originalEvent, v = p.button === 0 && p.ctrlKey === !0;
          (p.button === 2 || v) && m.preventDefault();
        }),
        onFocusOutside: yl(
          o.onFocusOutside,
          (m) => m.preventDefault()
        )
      }
    );
  }, "DialogContentModal")
), rC = /* @__PURE__ */ w.forwardRef(
  // blank line to reduce diff noise
  /* @__PURE__ */ St(function(o, r) {
    const c = yn(Ku, o.__scopeDialog), s = w.useRef(!1), d = w.useRef(!1);
    return /* @__PURE__ */ E.jsx(
      $h,
      {
        ...o,
        ref: r,
        trapFocus: !1,
        disableOutsidePointerEvents: !1,
        onCloseAutoFocus: (m) => {
          var p, v;
          (p = o.onCloseAutoFocus) == null || p.call(o, m), m.defaultPrevented || (s.current || (v = c.triggerRef.current) == null || v.focus(), m.preventDefault()), s.current = !1, d.current = !1;
        },
        onInteractOutside: (m) => {
          var S, b;
          (S = o.onInteractOutside) == null || S.call(o, m), m.defaultPrevented || (s.current = !0, m.detail.originalEvent.type === "pointerdown" && (d.current = !0));
          const p = m.target;
          ((b = c.triggerRef.current) == null ? void 0 : b.contains(p)) && m.preventDefault(), m.detail.originalEvent.type === "focusin" && d.current && m.preventDefault();
        }
      }
    );
  }, "DialogContentNonModal")
), $h = /* @__PURE__ */ w.forwardRef(
  // blank line to reduce diff noise
  /* @__PURE__ */ St(function(o, r) {
    const {
      __scopeDialog: c,
      trapFocus: s,
      onOpenAutoFocus: d,
      onCloseAutoFocus: m,
      "aria-describedby": p,
      children: v,
      id: S,
      ...b
    } = o, h = yn(Ku, c);
    Rf();
    const { setContentId: _ } = h;
    return kt(() => (_(Yo(S) || void 0), () => _(void 0)), [S, _]), /* @__PURE__ */ E.jsx(Ch, { registry: h.branchRegistry, children: /* @__PURE__ */ E.jsx(
      nb,
      {
        asChild: !0,
        loop: !0,
        trapped: s,
        branches: h.branchNodes,
        onMountAutoFocus: d,
        onUnmountAutoFocus: m,
        children: /* @__PURE__ */ E.jsx(
          W_,
          {
            role: "dialog",
            id: h.contentId,
            "aria-labelledby": h.titlePresent ? h.titleId : void 0,
            "aria-describedby": h.descriptionPresent ? Ih(p, ...h.descriptionIds) : p,
            "data-state": zf(h.open),
            ...b,
            ref: r,
            deferPointerDownOutside: !0,
            onDismiss: () => h.onOpenChange(!1),
            children: v
          }
        )
      }
    ) });
  }, "DialogContentImpl")
), cC = /* @__PURE__ */ w.forwardRef(
  /* @__PURE__ */ St(function(o, r) {
    const { __scopeDialog: c, id: s, ...d } = o, m = yn("DialogTitle", c), { setTitleCount: p, setTitleId: v } = m;
    return kt(() => (p((S) => S + 1), () => p((S) => S - 1)), [p]), kt(() => (v(Yo(s) || void 0), () => v(void 0)), [s, v]), /* @__PURE__ */ E.jsx(Zl.h2, { id: m.titleId, ...d, ref: r });
  }, "DialogTitle")
), sC = /* @__PURE__ */ w.forwardRef(
  // blank line to reduce diff noise
  /* @__PURE__ */ St(function(o, r) {
    const { __scopeDialog: c, id: s, ...d } = o, m = yn("DialogDescription", c), { setDescriptionIds: p } = m, v = Vo(), S = Yo(s) || v;
    return kt(() => (p((b) => {
      if (b.has(S))
        return b;
      const h = new Set(b);
      return h.add(S), h;
    }), () => {
      p((b) => {
        const h = new Set(b);
        return h.delete(S), h.size === b.size ? b : h;
      });
    }), [p, S]), /* @__PURE__ */ E.jsx(Zl.p, { id: S, ...d, ref: r });
  }, "DialogDescription")
), fC = "DialogClose", dC = /* @__PURE__ */ w.forwardRef(
  /* @__PURE__ */ St(function(o, r) {
    const { __scopeDialog: c, ...s } = o, d = yn(fC, c);
    return /* @__PURE__ */ E.jsx(
      Zl.button,
      {
        type: "button",
        ...s,
        ref: r,
        onClick: yl(o.onClick, () => d.onOpenChange(!1))
      }
    );
  }, "DialogClose")
);
function Ih(...a) {
  const o = /* @__PURE__ */ new Set();
  for (const r of a)
    if (typeof r == "string")
      for (const c of r.trim().split(/\s+/))
        c && o.add(c);
  return o.size > 0 ? Array.from(o).join(" ") : void 0;
}
St(Ih, "concatAriaDescribedby");
function zf(a) {
  return a ? "open" : "closed";
}
St(zf, "getState");
function Yo(a) {
  return typeof a == "number" ? String(a) : a;
}
St(Yo, "toValidId");
const Ql = Hv.forwardRef(
  function({ className: o = "", variant: r = "secondary", ...c }, s) {
    return /* @__PURE__ */ E.jsx("button", { ref: s, className: `pc-button pc-button--${r} ${o}`, ...c });
  }
);
function Mv({ className: a = "", ...o }) {
  return /* @__PURE__ */ E.jsx("input", { className: `pc-input ${a}`, ...o });
}
function Qu({ className: a = "", ...o }) {
  return /* @__PURE__ */ E.jsx("select", { className: `pc-input ${a}`, ...o });
}
function gC({ tone: a, children: o }) {
  return /* @__PURE__ */ E.jsx("span", { className: `pc-badge pc-badge--${a}`, children: o });
}
const Jh = eC;
function Ph({ title: a, description: o, closeLabel: r, children: c }) {
  return /* @__PURE__ */ E.jsxs(nC, { children: [
    /* @__PURE__ */ E.jsx(lC, { className: "pc-overlay" }),
    /* @__PURE__ */ E.jsxs(iC, { className: "pc-sheet", children: [
      /* @__PURE__ */ E.jsxs("header", { className: "pc-sheet__header", children: [
        /* @__PURE__ */ E.jsxs("div", { children: [
          /* @__PURE__ */ E.jsx(cC, { children: a }),
          /* @__PURE__ */ E.jsx(sC, { children: o })
        ] }),
        /* @__PURE__ */ E.jsx(dC, { className: "pc-icon-button", "aria-label": r, children: /* @__PURE__ */ E.jsx(l_, { "aria-hidden": "true", size: 18 }) })
      ] }),
      /* @__PURE__ */ E.jsx("div", { className: "pc-sheet__body", children: c })
    ] })
  ] });
}
const mC = {
  eyebrow: "Code operations",
  title: "Resources",
  description: "Inspect coding runtimes and workspaces owned by this organization.",
  refresh: "Refresh",
  runtimes: "Runtimes",
  workspaces: "Workspaces",
  tenantBoundary: "Organization boundary",
  tenantBoundaryDescription: "Only resources authorized for your current organization are returned. Tenant identity never comes from this page.",
  runtimeFilters: "Runtime filters",
  workspaceFilters: "Workspace filters",
  state: "State",
  driver: "Driver",
  userId: "User ID",
  executionProfile: "Execution profile",
  allStates: "All states",
  allDrivers: "All drivers",
  filterUserPlaceholder: "Exact user ID",
  filterProfilePlaceholder: "Exact profile",
  applyFilters: "Apply filters",
  clearFilters: "Clear",
  invalidFilter: "Use an exact ID containing only letters, numbers, dot, underscore, colon, or hyphen.",
  sortBy: "Sort by",
  direction: "Direction",
  updated: "Updated",
  created: "Created",
  ascending: "Ascending",
  descending: "Descending",
  runtimeId: "Runtime ID",
  workspaceId: "Workspace ID",
  status: "Status",
  resources: "Resources",
  runtime: "Runtime",
  profile: "Profile",
  path: "Relative path",
  details: "Details",
  runtimeDetails: "Runtime details",
  runtimeDetailsDescription: "Read-only launch, health, capacity, and policy facts. Internal endpoints and credentials are never exposed.",
  workspaceDetails: "Workspace details",
  workspaceDetailsDescription: "Read-only workspace identity and lifecycle facts. This view does not provide file or terminal access.",
  relatedWorkspaces: "Related workspaces",
  relatedSummary: "Showing {shown} of {total}",
  noRelatedWorkspaces: "No workspaces are bound to this runtime.",
  relatedWorkspacesFailed: "Related workspaces could not be loaded.",
  close: "Close",
  identity: "Identity",
  health: "Health",
  capacity: "Capacity",
  launchFacts: "Immutable launch facts",
  imageReference: "Image reference",
  imageDigest: "Image digest",
  nodeId: "Node ID",
  notApplicable: "Not applicable",
  notReported: "Not reported",
  observed: "Last observed",
  securityProfile: "Security profile revision",
  networkPolicy: "Network policy revision",
  fencingRevision: "Fencing revision",
  cpu: "CPU",
  memory: "Memory",
  volume: "Volume",
  pidLimit: "PID limit",
  idleTimeout: "Idle timeout",
  readOnlyRoot: "Read-only root filesystem",
  yes: "Yes",
  no: "No",
  loadingRuntimes: "Loading runtimes…",
  loadingWorkspaces: "Loading workspaces…",
  emptyRuntimes: "No runtimes match these filters in this organization.",
  emptyWorkspaces: "No workspaces match these filters in this organization.",
  loadFailed: "Resources could not be loaded.",
  forbidden: "You do not have organization-wide permission to view these resources.",
  rateLimited: "Too many requests. Wait briefly and try again.",
  retry: "Retry",
  stale: "Showing the last successful result. Refresh to verify current state.",
  pageSummary: "{start}–{end} of {total}",
  pageNumber: "Page {page} of {pages}",
  previous: "Previous",
  next: "Next",
  rowsPerPage: "Rows per page",
  openDetails: "Open details for {id}",
  ready: "Ready",
  provisioning: "Provisioning",
  stopping: "Stopping",
  stopped: "Stopped",
  failed: "Failed",
  active: "Active",
  deleting: "Deleting",
  local_docker: "Local Docker",
  remote_docker: "Remote Docker",
  kubernetes: "Kubernetes",
  secondShort: "{value}s",
  minuteShort: "{value}m",
  hourShort: "{value}h"
}, pC = {
  eyebrow: "コード運用",
  title: "リソース",
  description: "現在の組織が所有する Coding Runtime と Workspace を確認します。",
  refresh: "更新",
  runtimes: "Runtime",
  workspaces: "Workspace",
  tenantBoundary: "組織の境界",
  tenantBoundaryDescription: "現在の組織で許可されたリソースだけを返します。このページからテナント ID は送信しません。",
  runtimeFilters: "Runtime フィルター",
  workspaceFilters: "Workspace フィルター",
  state: "状態",
  driver: "ドライバー",
  userId: "ユーザー ID",
  executionProfile: "実行プロファイル",
  allStates: "すべての状態",
  allDrivers: "すべてのドライバー",
  filterUserPlaceholder: "完全なユーザー ID",
  filterProfilePlaceholder: "完全なプロファイル",
  applyFilters: "適用",
  clearFilters: "クリア",
  invalidFilter: "完全な ID を入力してください。使用できる文字は英数字、ピリオド、アンダースコア、コロン、ハイフンです。",
  sortBy: "並び順",
  direction: "方向",
  updated: "更新日時",
  created: "作成日時",
  ascending: "昇順",
  descending: "降順",
  runtimeId: "Runtime ID",
  workspaceId: "Workspace ID",
  status: "状態",
  resources: "リソース",
  runtime: "Runtime",
  profile: "プロファイル",
  path: "相対パス",
  details: "詳細",
  runtimeDetails: "Runtime の詳細",
  runtimeDetailsDescription: "起動、状態、容量、ポリシーを読み取り専用で確認します。内部 Endpoint や認証情報は表示しません。",
  workspaceDetails: "Workspace の詳細",
  workspaceDetailsDescription: "Workspace の識別情報とライフサイクルを読み取り専用で確認します。ファイルやターミナルにはアクセスできません。",
  relatedWorkspaces: "関連 Workspace",
  relatedSummary: "{total} 件中 {shown} 件を表示",
  noRelatedWorkspaces: "この Runtime に紐づく Workspace はありません。",
  relatedWorkspacesFailed: "関連 Workspace を読み込めませんでした。",
  close: "閉じる",
  identity: "識別情報",
  health: "ヘルス",
  capacity: "容量",
  launchFacts: "変更不可の起動情報",
  imageReference: "イメージ参照",
  imageDigest: "イメージ Digest",
  nodeId: "ノード ID",
  notApplicable: "対象外",
  notReported: "未報告",
  observed: "最終観測",
  securityProfile: "セキュリティプロファイルのリビジョン",
  networkPolicy: "ネットワークポリシーのリビジョン",
  fencingRevision: "フェンシングリビジョン",
  cpu: "CPU",
  memory: "メモリ",
  volume: "ボリューム",
  pidLimit: "PID 上限",
  idleTimeout: "アイドルタイムアウト",
  readOnlyRoot: "読み取り専用ルートファイルシステム",
  yes: "はい",
  no: "いいえ",
  loadingRuntimes: "Runtime を読み込んでいます…",
  loadingWorkspaces: "Workspace を読み込んでいます…",
  emptyRuntimes: "この組織には条件に一致する Runtime がありません。",
  emptyWorkspaces: "この組織には条件に一致する Workspace がありません。",
  loadFailed: "リソースを読み込めませんでした。",
  forbidden: "組織全体のリソースを表示する権限がありません。",
  rateLimited: "リクエストが多すぎます。しばらく待って再試行してください。",
  retry: "再試行",
  stale: "最後に成功した結果を表示しています。更新して現在の状態を確認してください。",
  pageSummary: "{start}～{end} / {total}",
  pageNumber: "{pages} ページ中 {page} ページ",
  previous: "前へ",
  next: "次へ",
  rowsPerPage: "1 ページの行数",
  openDetails: "{id} の詳細を開く",
  ready: "準備完了",
  provisioning: "準備中",
  stopping: "停止中",
  stopped: "停止済み",
  failed: "失敗",
  active: "有効",
  deleting: "削除中",
  local_docker: "ローカル Docker",
  remote_docker: "リモート Docker",
  kubernetes: "Kubernetes",
  secondShort: "{value} 秒",
  minuteShort: "{value} 分",
  hourShort: "{value} 時間"
}, vC = {
  eyebrow: "编码运维",
  title: "资源",
  description: "查看当前组织拥有的编码 Runtime 和 Workspace。",
  refresh: "刷新",
  runtimes: "Runtime",
  workspaces: "Workspace",
  tenantBoundary: "组织边界",
  tenantBoundaryDescription: "仅返回你在当前组织中获准查看的资源；本页面不会自行提交租户身份。",
  runtimeFilters: "Runtime 筛选",
  workspaceFilters: "Workspace 筛选",
  state: "状态",
  driver: "驱动",
  userId: "用户 ID",
  executionProfile: "执行规格",
  allStates: "全部状态",
  allDrivers: "全部驱动",
  filterUserPlaceholder: "精确用户 ID",
  filterProfilePlaceholder: "精确执行规格",
  applyFilters: "应用筛选",
  clearFilters: "清除",
  invalidFilter: "请输入精确 ID，只能包含字母、数字、点、下划线、冒号或连字符。",
  sortBy: "排序字段",
  direction: "排序方向",
  updated: "更新时间",
  created: "创建时间",
  ascending: "升序",
  descending: "降序",
  runtimeId: "Runtime ID",
  workspaceId: "Workspace ID",
  status: "状态",
  resources: "资源",
  runtime: "Runtime",
  profile: "规格",
  path: "相对路径",
  details: "详情",
  runtimeDetails: "Runtime 详情",
  runtimeDetailsDescription: "只读核对启动、健康、容量和策略事实；不暴露内部地址或凭据。",
  workspaceDetails: "Workspace 详情",
  workspaceDetailsDescription: "只读核对 Workspace 身份和生命周期；这里不提供文件或终端访问。",
  relatedWorkspaces: "关联 Workspace",
  relatedSummary: "显示 {shown} 条，共 {total} 条",
  noRelatedWorkspaces: "该 Runtime 尚未绑定 Workspace。",
  relatedWorkspacesFailed: "无法加载关联 Workspace。",
  close: "关闭",
  identity: "身份",
  health: "健康状态",
  capacity: "容量",
  launchFacts: "不可变启动事实",
  imageReference: "镜像引用",
  imageDigest: "镜像 Digest",
  nodeId: "节点 ID",
  notApplicable: "不适用",
  notReported: "未上报",
  observed: "最近观测",
  securityProfile: "安全策略版本",
  networkPolicy: "网络策略版本",
  fencingRevision: "隔离代次",
  cpu: "CPU",
  memory: "内存",
  volume: "存储卷",
  pidLimit: "PID 上限",
  idleTimeout: "空闲超时",
  readOnlyRoot: "只读根文件系统",
  yes: "是",
  no: "否",
  loadingRuntimes: "正在加载 Runtime…",
  loadingWorkspaces: "正在加载 Workspace…",
  emptyRuntimes: "当前组织没有符合筛选条件的 Runtime。",
  emptyWorkspaces: "当前组织没有符合筛选条件的 Workspace。",
  loadFailed: "无法加载资源。",
  forbidden: "你没有查看当前组织全部资源的权限。",
  rateLimited: "请求过于频繁，请稍后重试。",
  retry: "重试",
  stale: "正在显示上一次成功结果，请刷新确认当前状态。",
  pageSummary: "第 {start}–{end} 条，共 {total} 条",
  pageNumber: "第 {page} 页，共 {pages} 页",
  previous: "上一页",
  next: "下一页",
  rowsPerPage: "每页行数",
  openDetails: "打开 {id} 的详情",
  ready: "就绪",
  provisioning: "创建中",
  stopping: "停止中",
  stopped: "已停止",
  failed: "失败",
  active: "可用",
  deleting: "删除中",
  local_docker: "本地 Docker",
  remote_docker: "远程 Docker",
  kubernetes: "Kubernetes",
  secondShort: "{value} 秒",
  minuteShort: "{value} 分钟",
  hourShort: "{value} 小时"
}, hC = { "en-US": mC, "zh-CN": vC, "ja-JP": pC };
function yC(a) {
  const o = a.trim().toLowerCase();
  return o === "zh" || o.startsWith("zh-") ? "zh-CN" : o === "ja" || o.startsWith("ja-") ? "ja-JP" : "en-US";
}
function SC(a) {
  const o = yC(a), r = hC[o], c = new Intl.DateTimeFormat(o, { dateStyle: "medium", timeStyle: "short" }), s = new Intl.NumberFormat(o), d = new Intl.NumberFormat(o, { maximumFractionDigits: 1 });
  return {
    locale: o,
    text(m, p = {}) {
      return Object.entries(p).reduce((v, [S, b]) => v.replaceAll(`{${S}}`, String(b)), r[m]);
    },
    dateTime(m) {
      return c.format(new Date(m));
    },
    bytes(m) {
      const p = ["B", "KiB", "MiB", "GiB", "TiB"];
      let v = m, S = p[0];
      for (let b = 1; b < p.length && v >= 1024; b += 1)
        v /= 1024, S = p[b];
      return `${d.format(v)} ${S}`;
    },
    number(m) {
      return s.format(m);
    },
    duration(m) {
      return m >= 36e5 && m % 36e5 === 0 ? this.text("hourShort", { value: s.format(m / 36e5) }) : m >= 6e4 && m % 6e4 === 0 ? this.text("minuteShort", { value: s.format(m / 6e4) }) : this.text("secondShort", { value: s.format(Math.round(m / 1e3)) });
    }
  };
}
const Av = { page: 1, pageSize: 25, sort: "updated_at", direction: "desc" };
function _C({ host: a }) {
  const o = w.useMemo(() => SC(a.locale), [a.locale]), r = w.useMemo(() => new d_(a), [a]), [c, s] = w.useState("runtimes"), [d, m] = w.useState(Av), [p, v] = w.useState({ state: "", driver: "", userId: "", executionProfile: "" }), [S, b] = w.useState(!1), [h, _] = w.useState({ loading: !0 }), [O, N] = w.useState({ loading: !1 }), [j, L] = w.useState(), [B, $] = w.useState(), [Q, te] = w.useState(0);
  w.useEffect(() => {
    const P = new AbortController();
    return c === "runtimes" ? (_((ce) => ({ ...ce, loading: !0, error: void 0 })), r.listRuntimes(d, P.signal).then(
      (ce) => _({ loading: !1, value: ce, refreshedAt: Date.now() }),
      (ce) => {
        P.signal.aborted || _((_e) => ff(_e, ce));
      }
    )) : (N((ce) => ({ ...ce, loading: !0, error: void 0 })), r.listWorkspaces(d, P.signal).then(
      (ce) => N({ loading: !1, value: ce, refreshedAt: Date.now() }),
      (ce) => {
        P.signal.aborted || N((_e) => ff(_e, ce));
      }
    )), () => P.abort();
  }, [r, c, d, Q]);
  const V = c === "runtimes" ? h : O;
  function X(P) {
    s(P), m(Av), v({ state: "", driver: "", userId: "", executionProfile: "" }), b(!1), L(void 0), $(void 0);
  }
  function q(P) {
    P.preventDefault();
    const ce = p.userId.trim(), _e = p.executionProfile.trim();
    if (![ce, _e].every((se) => se === "" || OC(se))) {
      b(!0);
      return;
    }
    b(!1), m((se) => ({
      ...se,
      page: 1,
      ...p.state ? { state: p.state } : { state: void 0 },
      ...c === "runtimes" && p.driver ? { driver: p.driver } : { driver: void 0 },
      ...ce ? { userId: ce } : { userId: void 0 },
      ..._e ? { executionProfile: _e } : { executionProfile: void 0 }
    }));
  }
  function F() {
    v({ state: "", driver: "", userId: "", executionProfile: "" }), b(!1), m((P) => ({ ...P, page: 1, state: void 0, driver: void 0, userId: void 0, executionProfile: void 0 }));
  }
  return /* @__PURE__ */ E.jsxs("main", { className: "pc-page", children: [
    /* @__PURE__ */ E.jsxs("header", { className: "pc-page__header", children: [
      /* @__PURE__ */ E.jsxs("div", { children: [
        /* @__PURE__ */ E.jsx("p", { className: "pc-eyebrow", children: o.text("eyebrow") }),
        /* @__PURE__ */ E.jsx("h1", { children: o.text("title") }),
        /* @__PURE__ */ E.jsx("p", { children: o.text("description") })
      ] }),
      /* @__PURE__ */ E.jsxs(Ql, { onClick: () => te((P) => P + 1), disabled: V.loading, children: [
        /* @__PURE__ */ E.jsx(t_, { "aria-hidden": "true", size: 15 }),
        o.text("refresh")
      ] })
    ] }),
    /* @__PURE__ */ E.jsxs("section", { className: "pc-boundary", children: [
      /* @__PURE__ */ E.jsx(n_, { "aria-hidden": "true", size: 19 }),
      /* @__PURE__ */ E.jsxs("div", { children: [
        /* @__PURE__ */ E.jsx("strong", { children: o.text("tenantBoundary") }),
        /* @__PURE__ */ E.jsx("span", { children: o.text("tenantBoundaryDescription") })
      ] })
    ] }),
    /* @__PURE__ */ E.jsxs("div", { className: "pc-tabs", role: "tablist", "aria-label": o.text("title"), children: [
      /* @__PURE__ */ E.jsx("button", { role: "tab", "aria-selected": c === "runtimes", onClick: () => X("runtimes"), children: o.text("runtimes") }),
      /* @__PURE__ */ E.jsx("button", { role: "tab", "aria-selected": c === "workspaces", onClick: () => X("workspaces"), children: o.text("workspaces") })
    ] }),
    /* @__PURE__ */ E.jsxs("section", { className: "pc-workspace", role: "tabpanel", children: [
      /* @__PURE__ */ E.jsx(bC, { tab: c, query: d, draft: p, setDraft: (P) => {
        v(P), b(!1);
      }, filterError: S, setQuery: m, apply: q, clear: F, t: o }),
      c === "runtimes" ? /* @__PURE__ */ E.jsx(CC, { state: h, query: d, t: o, retry: () => te((P) => P + 1), select: L }) : /* @__PURE__ */ E.jsx(EC, { state: O, query: d, t: o, retry: () => te((P) => P + 1), select: $ }),
      c === "runtimes" ? /* @__PURE__ */ E.jsx(Nv, { state: h, query: d, setQuery: m, t: o }) : /* @__PURE__ */ E.jsx(Nv, { state: O, query: d, setQuery: m, t: o })
    ] }),
    /* @__PURE__ */ E.jsx(xC, { value: j, client: r, t: o, close: () => L(void 0) }),
    /* @__PURE__ */ E.jsx(TC, { value: B, t: o, close: () => $(void 0) })
  ] });
}
function bC({ tab: a, query: o, draft: r, setDraft: c, filterError: s, setQuery: d, apply: m, clear: p, t: v }) {
  const S = ["provisioning", "ready", "stopping", "stopped", "failed"], b = ["active", "deleting"], h = (_, O) => c({ ...r, [_]: O });
  return /* @__PURE__ */ E.jsxs("form", { className: "pc-toolbar", onSubmit: m, "aria-label": v.text(a === "runtimes" ? "runtimeFilters" : "workspaceFilters"), children: [
    /* @__PURE__ */ E.jsxs("div", { className: "pc-filter-grid", children: [
      /* @__PURE__ */ E.jsxs("label", { children: [
        /* @__PURE__ */ E.jsx("span", { children: v.text("state") }),
        /* @__PURE__ */ E.jsxs(Qu, { value: r.state, onChange: (_) => h("state", _.target.value), children: [
          /* @__PURE__ */ E.jsx("option", { value: "", children: v.text("allStates") }),
          (a === "runtimes" ? S : b).map((_) => /* @__PURE__ */ E.jsx("option", { value: _, children: v.text(_) }, _))
        ] })
      ] }),
      a === "runtimes" ? /* @__PURE__ */ E.jsxs("label", { children: [
        /* @__PURE__ */ E.jsx("span", { children: v.text("driver") }),
        /* @__PURE__ */ E.jsxs(Qu, { value: r.driver, onChange: (_) => h("driver", _.target.value), children: [
          /* @__PURE__ */ E.jsx("option", { value: "", children: v.text("allDrivers") }),
          ["local_docker", "remote_docker", "kubernetes"].map((_) => /* @__PURE__ */ E.jsx("option", { value: _, children: v.text(_) }, _))
        ] })
      ] }) : null,
      /* @__PURE__ */ E.jsxs("label", { children: [
        /* @__PURE__ */ E.jsx("span", { children: v.text("userId") }),
        /* @__PURE__ */ E.jsx(Mv, { value: r.userId, "aria-invalid": s || void 0, maxLength: 191, onChange: (_) => h("userId", _.target.value), placeholder: v.text("filterUserPlaceholder") })
      ] }),
      /* @__PURE__ */ E.jsxs("label", { children: [
        /* @__PURE__ */ E.jsx("span", { children: v.text("executionProfile") }),
        /* @__PURE__ */ E.jsx(Mv, { value: r.executionProfile, "aria-invalid": s || void 0, maxLength: 191, onChange: (_) => h("executionProfile", _.target.value), placeholder: v.text("filterProfilePlaceholder") })
      ] })
    ] }),
    /* @__PURE__ */ E.jsxs("div", { className: "pc-toolbar__controls", children: [
      /* @__PURE__ */ E.jsxs("label", { children: [
        /* @__PURE__ */ E.jsx("span", { children: v.text("sortBy") }),
        /* @__PURE__ */ E.jsxs(Qu, { value: o.sort, onChange: (_) => d((O) => ({ ...O, page: 1, sort: _.target.value })), children: [
          /* @__PURE__ */ E.jsx("option", { value: "updated_at", children: v.text("updated") }),
          /* @__PURE__ */ E.jsx("option", { value: "created_at", children: v.text("created") }),
          /* @__PURE__ */ E.jsx("option", { value: "state", children: v.text("state") }),
          /* @__PURE__ */ E.jsx("option", { value: "user_id", children: v.text("userId") })
        ] })
      ] }),
      /* @__PURE__ */ E.jsxs("label", { children: [
        /* @__PURE__ */ E.jsx("span", { children: v.text("direction") }),
        /* @__PURE__ */ E.jsxs(Qu, { value: o.direction, onChange: (_) => d((O) => ({ ...O, page: 1, direction: _.target.value })), children: [
          /* @__PURE__ */ E.jsx("option", { value: "desc", children: v.text("descending") }),
          /* @__PURE__ */ E.jsx("option", { value: "asc", children: v.text("ascending") })
        ] })
      ] }),
      /* @__PURE__ */ E.jsxs("div", { className: "pc-toolbar__actions", children: [
        /* @__PURE__ */ E.jsx(Ql, { type: "button", variant: "ghost", onClick: p, children: v.text("clearFilters") }),
        /* @__PURE__ */ E.jsx(Ql, { type: "submit", variant: "primary", children: v.text("applyFilters") })
      ] })
    ] }),
    s ? /* @__PURE__ */ E.jsx("p", { className: "pc-filter-error", role: "alert", children: v.text("invalidFilter") }) : null
  ] });
}
function CC({ state: a, query: o, t: r, retry: c, select: s }) {
  var m;
  const d = w.useMemo(() => [
    { id: "runtime", header: r.text("runtimeId"), cell: ({ row: p }) => /* @__PURE__ */ E.jsx(Wh, { primary: p.original.runtimeId, secondary: p.original.executionProfile }) },
    { id: "user", header: r.text("userId"), cell: ({ row: p }) => /* @__PURE__ */ E.jsx("code", { children: p.original.userId }) },
    { id: "status", header: r.text("status"), cell: ({ row: p }) => /* @__PURE__ */ E.jsx($u, { value: p.original.state, t: r }) },
    { id: "driver", header: r.text("driver"), cell: ({ row: p }) => r.text(p.original.driver) },
    { id: "resources", header: r.text("resources"), cell: ({ row: p }) => `${r.number(p.original.cpuCount)} ${r.text("cpu")} · ${r.bytes(p.original.memoryBytes)}` },
    { id: "updated", header: r.text("updated"), cell: ({ row: p }) => /* @__PURE__ */ E.jsx("time", { dateTime: new Date(p.original.updatedAtMilliseconds).toISOString(), children: r.dateTime(p.original.updatedAtMilliseconds) }) },
    { id: "open", header: r.text("details"), cell: ({ row: p }) => /* @__PURE__ */ E.jsx(Ql, { variant: "ghost", "aria-label": r.text("openDetails", { id: p.original.runtimeId }), onClick: (v) => {
      v.stopPropagation(), s(p.original);
    }, children: /* @__PURE__ */ E.jsx(Ho, { "aria-hidden": "true", size: 17 }) }) }
  ], [s, r]);
  return /* @__PURE__ */ E.jsx(kh, { data: ((m = a.value) == null ? void 0 : m.items) ?? [], columns: d, state: a, query: o, empty: r.text("emptyRuntimes"), loading: r.text("loadingRuntimes"), t: r, retry: c, rowId: (p) => p.runtimeId, select: s, mobile: (p) => /* @__PURE__ */ E.jsxs(E.Fragment, { children: [
    /* @__PURE__ */ E.jsxs("div", { children: [
      /* @__PURE__ */ E.jsx($u, { value: p.state, t: r }),
      /* @__PURE__ */ E.jsx("strong", { children: p.runtimeId }),
      /* @__PURE__ */ E.jsx(Ho, { "aria-hidden": "true", size: 17 })
    ] }),
    /* @__PURE__ */ E.jsxs("span", { children: [
      p.userId,
      " · ",
      r.text(p.driver)
    ] }),
    /* @__PURE__ */ E.jsxs("small", { children: [
      r.number(p.cpuCount),
      " ",
      r.text("cpu"),
      " · ",
      r.bytes(p.memoryBytes),
      " · ",
      r.dateTime(p.updatedAtMilliseconds)
    ] })
  ] }) });
}
function EC({ state: a, query: o, t: r, retry: c, select: s }) {
  var m;
  const d = w.useMemo(() => [
    { id: "workspace", header: r.text("workspaceId"), cell: ({ row: p }) => /* @__PURE__ */ E.jsx(Wh, { primary: p.original.workspaceId, secondary: p.original.executionProfile }) },
    { id: "user", header: r.text("userId"), cell: ({ row: p }) => /* @__PURE__ */ E.jsx("code", { children: p.original.userId }) },
    { id: "runtime", header: r.text("runtime"), cell: ({ row: p }) => /* @__PURE__ */ E.jsx("code", { children: p.original.runtimeId }) },
    { id: "status", header: r.text("status"), cell: ({ row: p }) => /* @__PURE__ */ E.jsx($u, { value: p.original.state, t: r }) },
    { id: "updated", header: r.text("updated"), cell: ({ row: p }) => /* @__PURE__ */ E.jsx("time", { dateTime: new Date(p.original.updatedAtMilliseconds).toISOString(), children: r.dateTime(p.original.updatedAtMilliseconds) }) },
    { id: "open", header: r.text("details"), cell: ({ row: p }) => /* @__PURE__ */ E.jsx(Ql, { variant: "ghost", "aria-label": r.text("openDetails", { id: p.original.workspaceId }), onClick: (v) => {
      v.stopPropagation(), s(p.original);
    }, children: /* @__PURE__ */ E.jsx(Ho, { "aria-hidden": "true", size: 17 }) }) }
  ], [s, r]);
  return /* @__PURE__ */ E.jsx(kh, { data: ((m = a.value) == null ? void 0 : m.items) ?? [], columns: d, state: a, query: o, empty: r.text("emptyWorkspaces"), loading: r.text("loadingWorkspaces"), t: r, retry: c, rowId: (p) => p.workspaceId, select: s, mobile: (p) => /* @__PURE__ */ E.jsxs(E.Fragment, { children: [
    /* @__PURE__ */ E.jsxs("div", { children: [
      /* @__PURE__ */ E.jsx($u, { value: p.state, t: r }),
      /* @__PURE__ */ E.jsx("strong", { children: p.workspaceId }),
      /* @__PURE__ */ E.jsx(Ho, { "aria-hidden": "true", size: 17 })
    ] }),
    /* @__PURE__ */ E.jsxs("span", { children: [
      p.userId,
      " · ",
      p.runtimeId
    ] }),
    /* @__PURE__ */ E.jsxs("small", { children: [
      p.executionProfile,
      " · ",
      r.dateTime(p.updatedAtMilliseconds)
    ] })
  ] }) });
}
function kh({ data: a, columns: o, state: r, empty: c, loading: s, t: d, retry: m, rowId: p, select: v, mobile: S }) {
  var _;
  const b = P1({ data: a, columns: o, getCoreRowModel: K1() }), h = r.error && !r.value;
  return /* @__PURE__ */ E.jsxs("div", { className: "pc-table-region", "aria-busy": r.loading, children: [
    r.error && r.value ? /* @__PURE__ */ E.jsxs("div", { className: "pc-stale", role: "status", children: [
      d.text("stale"),
      " ",
      /* @__PURE__ */ E.jsx("button", { onClick: m, children: d.text("retry") })
    ] }) : null,
    /* @__PURE__ */ E.jsx("div", { className: "pc-table-boundary", children: /* @__PURE__ */ E.jsxs("table", { className: "pc-table", children: [
      /* @__PURE__ */ E.jsx("thead", { children: b.getHeaderGroups().map((O) => /* @__PURE__ */ E.jsx("tr", { children: O.headers.map((N) => /* @__PURE__ */ E.jsx("th", { children: gv(N.column.columnDef.header, N.getContext()) }, N.id)) }, O.id)) }),
      /* @__PURE__ */ E.jsxs("tbody", { children: [
        r.loading && !r.value ? /* @__PURE__ */ E.jsx(Fs, { columns: o.length, text: s }) : null,
        h ? /* @__PURE__ */ E.jsx(Fs, { columns: o.length, text: DC(r.error, d), action: ((_ = r.error) == null ? void 0 : _.status) === 403 ? void 0 : d.text("retry"), onAction: m }) : null,
        !r.loading && !r.error && a.length === 0 ? /* @__PURE__ */ E.jsx(Fs, { columns: o.length, text: c }) : null,
        b.getRowModel().rows.map((O) => /* @__PURE__ */ E.jsx("tr", { tabIndex: 0, onClick: () => v(O.original), onKeyDown: (N) => {
          (N.key === "Enter" || N.key === " ") && (N.preventDefault(), v(O.original));
        }, children: O.getVisibleCells().map((N) => /* @__PURE__ */ E.jsx("td", { children: gv(N.column.columnDef.cell, N.getContext()) }, N.id)) }, p(O.original)))
      ] })
    ] }) }),
    /* @__PURE__ */ E.jsx("div", { className: "pc-mobile-list", children: !r.loading && !h && a.length === 0 ? /* @__PURE__ */ E.jsx("p", { className: "pc-state", children: c }) : a.map((O) => /* @__PURE__ */ E.jsx("button", { onClick: () => v(O), children: S(O) }, p(O))) })
  ] });
}
function Nv({ state: a, query: o, setQuery: r, t: c }) {
  var v;
  const s = ((v = a.value) == null ? void 0 : v.total) ?? 0, d = Math.max(1, Math.ceil(s / o.pageSize)), m = s === 0 ? 0 : (o.page - 1) * o.pageSize + 1, p = Math.min(s, o.page * o.pageSize);
  return /* @__PURE__ */ E.jsxs("footer", { className: "pc-pagination", children: [
    /* @__PURE__ */ E.jsx("span", { children: c.text("pageSummary", { start: c.number(m), end: c.number(p), total: c.number(s) }) }),
    /* @__PURE__ */ E.jsxs("div", { className: "pc-pagination__controls", children: [
      /* @__PURE__ */ E.jsxs("label", { children: [
        /* @__PURE__ */ E.jsx("span", { children: c.text("rowsPerPage") }),
        /* @__PURE__ */ E.jsxs(Qu, { value: o.pageSize, onChange: (S) => r((b) => ({ ...b, page: 1, pageSize: Number(S.target.value) })), children: [
          /* @__PURE__ */ E.jsx("option", { value: "25", children: "25" }),
          /* @__PURE__ */ E.jsx("option", { value: "50", children: "50" }),
          /* @__PURE__ */ E.jsx("option", { value: "100", children: "100" })
        ] })
      ] }),
      /* @__PURE__ */ E.jsx(Ql, { disabled: o.page <= 1 || a.loading, onClick: () => r((S) => ({ ...S, page: S.page - 1 })), children: c.text("previous") }),
      /* @__PURE__ */ E.jsx("span", { children: c.text("pageNumber", { page: o.page, pages: d }) }),
      /* @__PURE__ */ E.jsx(Ql, { disabled: o.page >= d || a.loading, onClick: () => r((S) => ({ ...S, page: S.page + 1 })), children: c.text("next") })
    ] })
  ] });
}
function xC({ value: a, client: o, t: r, close: c }) {
  return /* @__PURE__ */ E.jsx(Jh, { open: !!a, onOpenChange: (s) => {
    s || c();
  }, children: a ? /* @__PURE__ */ E.jsxs(Ph, { title: r.text("runtimeDetails"), description: r.text("runtimeDetailsDescription"), closeLabel: r.text("close"), children: [
    /* @__PURE__ */ E.jsx(qa, { title: r.text("identity"), values: [[r.text("runtimeId"), a.runtimeId], [r.text("userId"), a.userId], [r.text("executionProfile"), a.executionProfile], [r.text("driver"), r.text(a.driver)], [r.text("nodeId"), a.nodeId ?? r.text("notApplicable")]] }),
    /* @__PURE__ */ E.jsx(qa, { title: r.text("health"), values: [[r.text("status"), r.text(a.state)], [r.text("observed"), a.observedAtMilliseconds ? r.dateTime(a.observedAtMilliseconds) : r.text("notReported")], [r.text("created"), r.dateTime(a.createdAtMilliseconds)], [r.text("updated"), r.dateTime(a.updatedAtMilliseconds)]] }),
    /* @__PURE__ */ E.jsx(qa, { title: r.text("launchFacts"), values: [[r.text("imageReference"), a.imageReference], [r.text("imageDigest"), a.imageDigest], [r.text("securityProfile"), a.securityProfileRevision], [r.text("networkPolicy"), a.networkPolicyRevision], [r.text("fencingRevision"), r.number(a.fencingRevision)], [r.text("readOnlyRoot"), r.text(a.readOnlyRootFS ? "yes" : "no")]] }),
    /* @__PURE__ */ E.jsx(qa, { title: r.text("capacity"), values: [[r.text("cpu"), r.number(a.cpuCount)], [r.text("memory"), r.bytes(a.memoryBytes)], [r.text("volume"), r.bytes(a.volumeBytes)], [r.text("pidLimit"), r.number(a.pidLimit)], [r.text("idleTimeout"), r.duration(a.idleTimeoutMilliseconds)]] }),
    /* @__PURE__ */ E.jsx(RC, { runtime: a, client: o, t: r })
  ] }) : null });
}
function RC({ runtime: a, client: o, t: r }) {
  var p, v;
  const [c, s] = w.useState({ loading: !0 }), [d, m] = w.useState(0);
  return w.useEffect(() => {
    const S = new AbortController();
    return s((b) => ({ ...b, loading: !0, error: void 0 })), o.listWorkspaces({ page: 1, pageSize: 100, sort: "created_at", direction: "asc", runtimeId: a.runtimeId }, S.signal).then(
      (b) => s({ loading: !1, value: b, refreshedAt: Date.now() }),
      (b) => {
        S.signal.aborted || s((h) => ff(h, b));
      }
    ), () => S.abort();
  }, [o, a.runtimeId, d]), /* @__PURE__ */ E.jsxs("section", { className: "pc-detail-section pc-related", children: [
    /* @__PURE__ */ E.jsxs("div", { className: "pc-related__heading", children: [
      /* @__PURE__ */ E.jsx("h2", { children: r.text("relatedWorkspaces") }),
      c.value ? /* @__PURE__ */ E.jsx("span", { children: r.text("relatedSummary", { shown: r.number(c.value.items.length), total: r.number(c.value.total) }) }) : null
    ] }),
    c.loading && !c.value ? /* @__PURE__ */ E.jsx("p", { className: "pc-related__state", children: r.text("loadingWorkspaces") }) : null,
    c.error && !c.value ? /* @__PURE__ */ E.jsxs("p", { className: "pc-related__state", children: [
      r.text("relatedWorkspacesFailed"),
      " ",
      /* @__PURE__ */ E.jsx("button", { onClick: () => m((S) => S + 1), children: r.text("retry") })
    ] }) : null,
    !c.loading && ((p = c.value) == null ? void 0 : p.items.length) === 0 ? /* @__PURE__ */ E.jsx("p", { className: "pc-related__state", children: r.text("noRelatedWorkspaces") }) : null,
    /* @__PURE__ */ E.jsx("div", { className: "pc-related__list", children: (v = c.value) == null ? void 0 : v.items.map((S) => /* @__PURE__ */ E.jsxs("article", { children: [
      /* @__PURE__ */ E.jsxs("div", { children: [
        /* @__PURE__ */ E.jsx("strong", { children: S.workspaceId }),
        /* @__PURE__ */ E.jsx($u, { value: S.state, t: r })
      ] }),
      /* @__PURE__ */ E.jsx("span", { children: S.relativePath })
    ] }, S.workspaceId)) })
  ] });
}
function TC({ value: a, t: o, close: r }) {
  return /* @__PURE__ */ E.jsx(Jh, { open: !!a, onOpenChange: (c) => {
    c || r();
  }, children: a ? /* @__PURE__ */ E.jsxs(Ph, { title: o.text("workspaceDetails"), description: o.text("workspaceDetailsDescription"), closeLabel: o.text("close"), children: [
    /* @__PURE__ */ E.jsx(qa, { title: o.text("identity"), values: [[o.text("workspaceId"), a.workspaceId], [o.text("userId"), a.userId], [o.text("runtimeId"), a.runtimeId], [o.text("executionProfile"), a.executionProfile], [o.text("path"), a.relativePath]] }),
    /* @__PURE__ */ E.jsx(qa, { title: o.text("health"), values: [[o.text("status"), o.text(a.state)], [o.text("created"), o.dateTime(a.createdAtMilliseconds)], [o.text("updated"), o.dateTime(a.updatedAtMilliseconds)]] })
  ] }) : null });
}
function qa({ title: a, values: o }) {
  return /* @__PURE__ */ E.jsxs("section", { className: "pc-detail-section", children: [
    /* @__PURE__ */ E.jsx("h2", { children: a }),
    /* @__PURE__ */ E.jsx("dl", { children: o.map(([r, c]) => /* @__PURE__ */ E.jsxs("div", { children: [
      /* @__PURE__ */ E.jsx("dt", { children: r }),
      /* @__PURE__ */ E.jsx("dd", { children: c })
    ] }, r)) })
  ] });
}
function Wh({ primary: a, secondary: o }) {
  return /* @__PURE__ */ E.jsxs("span", { className: "pc-primary-cell", children: [
    /* @__PURE__ */ E.jsx("strong", { children: a }),
    /* @__PURE__ */ E.jsx("small", { children: o })
  ] });
}
function $u({ value: a, t: o }) {
  const r = a === "ready" || a === "active" ? "success" : a === "failed" ? "danger" : a === "provisioning" || a === "stopping" || a === "deleting" ? "warning" : "neutral";
  return /* @__PURE__ */ E.jsx(gC, { tone: r, children: o.text(a) });
}
function Fs({ columns: a, text: o, action: r, onAction: c }) {
  return /* @__PURE__ */ E.jsx("tr", { children: /* @__PURE__ */ E.jsx("td", { colSpan: a, children: /* @__PURE__ */ E.jsxs("div", { className: "pc-state", children: [
    o,
    r && c ? /* @__PURE__ */ E.jsx("button", { onClick: c, children: r }) : null
  ] }) }) });
}
function ff(a, o) {
  const r = o instanceof Ln ? o : new Ln(503, "request_failed");
  return { ...a, value: r.status === 401 || r.status === 403 ? void 0 : a.value, loading: !1, error: r };
}
function DC(a, o) {
  return (a == null ? void 0 : a.status) === 403 ? o.text("forbidden") : (a == null ? void 0 : a.status) === 429 ? o.text("rateLimited") : o.text("loadFailed");
}
function OC(a) {
  return /^[\p{L}\p{N}][\p{L}\p{N}_.:-]{0,190}$/u.test(a);
}
const wC = '/*! tailwindcss v4.3.5 | MIT License | https://tailwindcss.com */@layer utilities;:where(.pc-page,.pc-sheet),:where(.pc-page,.pc-sheet) *{box-sizing:border-box}:where(.pc-page,.pc-sheet){--pc-canvas:#f7f8fa;--pc-surface:#fff;--pc-subtle:#fafbfc;--pc-muted:#f0f2f5;--pc-text:#17191c;--pc-secondary:#62676f;--pc-tertiary:#8b919a;--pc-border:#e1e4e8;--pc-border-strong:#cbd0d7;--pc-action:#315fb5;--pc-action-hover:#264d96;--pc-focus:#78a0ea;--pc-success:#17734a;--pc-success-bg:#eaf7f0;--pc-warning:#965a0b;--pc-warning-bg:#fff4e2;--pc-danger:#ad342d;--pc-danger-bg:#fff0ef;color:var(--pc-text);font:14px/1.5 Inter,-apple-system,BlinkMacSystemFont,SF Pro Text,PingFang SC,Hiragino Sans,Yu Gothic UI,Microsoft YaHei,sans-serif}.pc-page{background:var(--pc-canvas);width:min(100%,1560px);min-height:100%;margin:0 auto;padding:28px}.pc-page__header{justify-content:space-between;align-items:flex-start;gap:28px;margin-bottom:17px;display:flex}.pc-page__header h1{letter-spacing:-.025em;margin:0;font-size:28px;font-weight:680;line-height:1.2}.pc-page__header p:not(.pc-eyebrow){max-width:720px;color:var(--pc-secondary);margin:6px 0 0}.pc-eyebrow{color:var(--pc-action);letter-spacing:.11em;text-transform:uppercase;margin:0 0 3px;font-size:11px;font-weight:750}.pc-boundary{color:#2e5188;background:#f5f8fe;border:1px solid #dbe4f4;border-radius:9px;grid-template-columns:auto minmax(0,1fr);align-items:center;gap:11px;min-height:58px;margin-bottom:16px;padding:10px 14px;display:grid}.pc-boundary div{gap:1px;display:grid}.pc-boundary strong{font-size:12px}.pc-boundary span{color:#597097;font-size:12px}.pc-tabs{border-bottom:1px solid var(--pc-border);gap:20px;min-height:43px;padding:0 6px;display:flex}.pc-tabs button{color:var(--pc-secondary);font:inherit;cursor:pointer;background:0 0;border:0;padding:0 2px;font-weight:650;position:relative}.pc-tabs button[aria-selected=true]{color:var(--pc-text)}.pc-tabs button[aria-selected=true]:after{background:var(--pc-action);content:"";height:2px;position:absolute;bottom:-1px;left:0;right:0}.pc-workspace{border:1px solid var(--pc-border);background:var(--pc-surface);border-top:0;border-radius:0 0 10px 10px;overflow:hidden}.pc-toolbar{border-bottom:1px solid var(--pc-border);background:var(--pc-subtle);grid-template-columns:minmax(0,1fr) auto;gap:16px;padding:13px 14px;display:grid}.pc-filter-grid{grid-template-columns:repeat(4,minmax(130px,1fr));gap:9px;display:grid}.pc-toolbar label{color:var(--pc-secondary);gap:4px;font-size:10px;font-weight:650;display:grid}.pc-toolbar__controls{align-items:end;gap:9px;display:flex}.pc-toolbar__controls label{width:130px}.pc-toolbar__actions{align-items:center;gap:5px;display:flex}.pc-filter-error{color:var(--pc-danger);background:var(--pc-danger-bg);border-radius:6px;grid-column:1/-1;margin:-6px 0 0;padding:7px 9px;font-size:11px}.pc-input[aria-invalid=true]{border-color:var(--pc-danger)}.pc-input{border:1px solid var(--pc-border-strong);width:100%;min-height:36px;color:var(--pc-text);background:var(--pc-surface);font:inherit;border-radius:7px;outline:0;padding:6px 9px;font-size:12px}.pc-input:focus-visible,.pc-button:focus-visible,.pc-icon-button:focus-visible,.pc-tabs button:focus-visible,.pc-table tbody tr:focus-visible,.pc-mobile-list button:focus-visible{outline:3px solid var(--pc-focus)}@supports (color:color-mix(in lab,red,red)){.pc-input:focus-visible,.pc-button:focus-visible,.pc-icon-button:focus-visible,.pc-tabs button:focus-visible,.pc-table tbody tr:focus-visible,.pc-mobile-list button:focus-visible{outline:3px solid color-mix(in srgb,var(--pc-focus) 48%,transparent)}}.pc-input:focus-visible,.pc-button:focus-visible,.pc-icon-button:focus-visible,.pc-tabs button:focus-visible,.pc-table tbody tr:focus-visible,.pc-mobile-list button:focus-visible{outline-offset:1px}.pc-button{border:1px solid var(--pc-border-strong);min-height:36px;color:var(--pc-text);background:var(--pc-surface);font:inherit;cursor:pointer;border-radius:7px;justify-content:center;align-items:center;gap:7px;padding:0 12px;font-size:12px;font-weight:650;display:inline-flex}.pc-button:hover:not(:disabled){background:var(--pc-muted)}.pc-button:disabled{opacity:.48;cursor:not-allowed}.pc-button--primary{border-color:var(--pc-action);color:#fff;background:var(--pc-action)}.pc-button--primary:hover:not(:disabled){background:var(--pc-action-hover)}.pc-button--ghost{min-height:30px;color:var(--pc-secondary);background:0 0;border-color:#0000;padding:0 7px}.pc-table-region{min-height:390px}.pc-table-boundary{overflow-x:auto}.pc-table{border-collapse:collapse;width:100%;min-width:920px}.pc-table th{border-bottom:1px solid var(--pc-border);height:38px;color:var(--pc-secondary);background:var(--pc-surface);letter-spacing:.015em;text-align:left;white-space:nowrap;padding:0 13px;font-size:10px;font-weight:700}.pc-table td{border-bottom:1px solid var(--pc-border);color:#383c42;height:57px;padding:8px 13px}.pc-table tbody tr{cursor:pointer;outline:0}.pc-table tbody tr:hover{background:#f8fafc}.pc-table code,.pc-detail-section dd{overflow-wrap:anywhere;font-family:SFMono-Regular,Consolas,monospace;font-size:11px}.pc-primary-cell{gap:2px;min-width:150px;display:grid}.pc-primary-cell strong{color:var(--pc-text);font-family:SFMono-Regular,Consolas,monospace;font-size:11px;font-weight:650}.pc-primary-cell small{color:var(--pc-tertiary);font-size:10px}.pc-badge{border-radius:999px;align-items:center;min-height:23px;padding:0 8px;font-size:10px;font-weight:700;display:inline-flex}.pc-badge--success{color:var(--pc-success);background:var(--pc-success-bg)}.pc-badge--warning{color:var(--pc-warning);background:var(--pc-warning-bg)}.pc-badge--danger{color:var(--pc-danger);background:var(--pc-danger-bg)}.pc-badge--neutral{color:var(--pc-secondary);background:var(--pc-muted)}.pc-state{min-height:245px;color:var(--pc-secondary);text-align:center;justify-content:center;align-items:center;gap:8px;display:flex}.pc-state button,.pc-stale button{color:var(--pc-action);font:inherit;cursor:pointer;background:0 0;border:0;padding:0;font-weight:650;text-decoration:underline}.pc-stale{color:var(--pc-warning);background:var(--pc-warning-bg);border-bottom:1px solid #f1d49f;padding:8px 13px;font-size:11px}.pc-pagination{border-top:1px solid var(--pc-border);min-height:55px;color:var(--pc-tertiary);justify-content:space-between;align-items:center;gap:16px;padding:8px 14px;font-size:11px;display:flex}.pc-pagination__controls{align-items:center;gap:8px;display:flex}.pc-pagination label{align-items:center;gap:7px;display:flex}.pc-pagination .pc-input{width:66px;min-height:32px}.pc-mobile-list{display:none}.pc-overlay{z-index:90;background:#13181f61;animation:.12s ease-out pc-fade-in;position:fixed;top:0;right:0;bottom:0;left:0}.pc-sheet{z-index:100;border-left:1px solid var(--pc-border);background:var(--pc-surface);outline:0;width:min(94vw,560px);height:100vh;position:fixed;top:0;right:0;overflow-y:auto;box-shadow:-16px 0 48px #11182729}.pc-sheet__header{border-bottom:1px solid var(--pc-border);justify-content:space-between;align-items:flex-start;gap:18px;padding:20px 22px 16px;display:flex}.pc-sheet__header h2{margin:0;font-size:19px;line-height:1.3}.pc-sheet__header p{color:var(--pc-secondary);margin:5px 0 0;font-size:12px}.pc-icon-button{width:34px;height:34px;color:var(--pc-secondary);cursor:pointer;background:0 0;border:1px solid #0000;border-radius:7px;flex:none;justify-content:center;align-items:center;display:inline-flex}.pc-icon-button:hover{background:var(--pc-muted)}.pc-sheet__body{gap:24px;padding:20px 22px 32px;display:grid}.pc-detail-section h2{margin:0 0 9px;font-size:13px}.pc-detail-section dl{border:1px solid var(--pc-border);border-radius:8px;grid-template-columns:1fr 1fr;margin:0;display:grid}.pc-detail-section dl div{border-right:1px solid var(--pc-border);border-bottom:1px solid var(--pc-border);min-width:0;padding:10px 12px}.pc-detail-section dl div:nth-child(2n){border-right:0}.pc-detail-section dl div:nth-last-child(-n+2){border-bottom:0}.pc-detail-section dl div:only-child{border:0}.pc-detail-section dt{color:var(--pc-tertiary);letter-spacing:.035em;text-transform:uppercase;margin-bottom:3px;font-size:9px;font-weight:650}.pc-detail-section dd{color:var(--pc-text);margin:0}.pc-related__heading{justify-content:space-between;align-items:center;gap:12px;display:flex}.pc-related__heading span{color:var(--pc-tertiary);font-size:10px}.pc-related__state{border:1px solid var(--pc-border);color:var(--pc-secondary);text-align:center;border-radius:8px;margin:0;padding:18px 12px}.pc-related__state button{color:var(--pc-action);font:inherit;cursor:pointer;background:0 0;border:0;padding:0;font-weight:650;text-decoration:underline}.pc-related__list{gap:7px;display:grid}.pc-related__list article{border:1px solid var(--pc-border);background:var(--pc-subtle);border-radius:8px;gap:4px;padding:10px 12px;display:grid}.pc-related__list article>div{justify-content:space-between;align-items:center;gap:10px;display:flex}.pc-related__list strong,.pc-related__list span{overflow-wrap:anywhere;font-family:SFMono-Regular,Consolas,monospace;font-size:10px}.pc-related__list span{color:var(--pc-tertiary)}@keyframes pc-fade-in{0%{opacity:0}to{opacity:1}}@media(max-width:1160px){.pc-toolbar{grid-template-columns:1fr}.pc-toolbar__controls{justify-content:flex-end}}@media(max-width:900px){.pc-page{padding:18px}.pc-page__header{gap:16px}.pc-filter-grid{grid-template-columns:1fr 1fr}.pc-toolbar__controls{grid-template-columns:1fr 1fr;display:grid}.pc-toolbar__controls label{width:auto}.pc-toolbar__actions{grid-column:1/-1;justify-content:flex-end}.pc-table-boundary{display:none}.pc-table-region{min-height:280px}.pc-mobile-list{gap:7px;padding:8px;display:grid}.pc-mobile-list>button{border:1px solid var(--pc-border);color:var(--pc-text);background:var(--pc-surface);font:inherit;text-align:left;cursor:pointer;border-radius:8px;gap:5px;padding:12px;display:grid}.pc-mobile-list>button:hover{background:var(--pc-subtle)}.pc-mobile-list>button>div{grid-template-columns:auto minmax(0,1fr) auto;align-items:center;gap:8px;display:grid}.pc-mobile-list strong{text-overflow:ellipsis;white-space:nowrap;font-family:SFMono-Regular,Consolas,monospace;font-size:11px;overflow:hidden}.pc-mobile-list span{color:var(--pc-secondary);font-size:11px}.pc-mobile-list small{color:var(--pc-tertiary);font-size:10px}.pc-pagination{flex-direction:column;align-items:flex-start}.pc-pagination__controls{flex-wrap:wrap;justify-content:flex-end;width:100%}}@media(max-width:620px){.pc-page__header{flex-direction:column;align-items:stretch}.pc-page__header>.pc-button{align-self:flex-start}.pc-filter-grid{grid-template-columns:1fr}.pc-boundary{align-items:start}.pc-sheet{width:100vw}.pc-detail-section dl{grid-template-columns:1fr}.pc-detail-section dl div,.pc-detail-section dl div:nth-child(2n),.pc-detail-section dl div:nth-last-child(-n+2){border-right:0;border-bottom:1px solid var(--pc-border)}.pc-detail-section dl div:last-child{border-bottom:0}.pc-pagination__controls label{justify-content:flex-end;width:100%}}@media(prefers-reduced-motion:reduce){.pc-overlay{animation:none}}', df = "praxis-control-module-v0.1.0";
let Zs = 0;
function zC(a, o) {
  if (!(a instanceof HTMLElement)) throw new TypeError("Praxis Control mount container is invalid");
  if (i_(o), !o.hasCapability(u_)) throw new TypeError("Praxis Control capability is missing");
  MC(), Zs += 1;
  const r = i1.createRoot(a);
  r.render(/* @__PURE__ */ E.jsx(_C, { host: o }));
  let c = !0;
  return { unmount() {
    var s;
    c && (c = !1, r.unmount(), Zs -= 1, Zs === 0 && ((s = document.querySelector(`style[data-praxis-module="${df}"]`)) == null || s.remove()));
  } };
}
function MC() {
  if (document.querySelector(`style[data-praxis-module="${df}"]`)) return;
  const a = document.createElement("style");
  a.dataset.praxisModule = df, a.textContent = wC, document.head.append(a);
}
var jv;
(jv = window.__PRAXIS_CONSOLE_SOURCE_MODULE_REGISTRY_V1__) == null || jv.register({ moduleKey: "praxis-control", ownerService: "praxis-control", version: "0.1.0", exports: { mountPraxisControlResourcesModule: zC } });
export {
  zC as mountPraxisControlResourcesModule
};
