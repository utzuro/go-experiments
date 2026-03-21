{ pkgs }:
let
  deps = with pkgs; [
    # useful tools
    awscli2
    jq
    pgcli
    lnav

    # deps
    pkg-config
    gcc
    gopls
    go
    protobuf
    openssl.dev
    openssl
    glib
    glib.dev
    util-linux.dev
    libuuid
    libuuid.dev
    zlib
  ];
in
pkgs.mkShell {
  name = "gin-shell";
  nativeBuildInputs = with pkgs; [ pkg-config cmake ];
  buildInputs = deps;
  env = {

    # NIXPKGS_ALLOW_UNFREE = 1;

    CGO_ENABLED = 1;

    ENVIRONMENT = "development";
    CONSOLE_LOG_LEVEL = "debug";
    SPAN_LOG_LEVEL = "debug";
  };

  shellHook = ''
    export PWD=$(pwd)
  '';

  buildPhase = ''
    NIX_CFLAGS_COMPILE="$(pkg-config --cflags openssl) $NIX_CFLAGS_COMPILE"
  '';
}
