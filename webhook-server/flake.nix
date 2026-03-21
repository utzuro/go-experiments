{
  description = "devenv";
  inputs = {
    nixpkgs.url = "nixpkgs/nixos-unstable";
    flake-parts.url = "github:hercules-ci/flake-parts";
    systems.url = "github:nix-systems/default";
    # process-compose-flake.url = "github:Platonic-Systems/process-compose-flake";
    services-flake.url = "github:juspay/services-flake";
  };
  outputs = inputs:
    inputs.flake-parts.lib.mkFlake { inherit inputs; } {
      systems = import inputs.systems;
      imports = [
        # inputs.process-compose-flake.flakeModule
      ];
      # flake.services.default = nix/stack.nix;

      perSystem = { self', pkgs, config, lib, ... }:
        let
          pkgs' = import inputs.nixpkgs {
            inherit (pkgs) system;
            config.allowUnfree = true;
          };
        in
        {

          devShells = {
            default = import ./default.nix { pkgs = pkgs'; };
          };

          # # Processes to run in backgound
          # process-compose."default" = {
          #   imports = [
          #     inputs.services-flake.processComposeModules.default
          #     inputs.self.services.default
          #   ];
          #   services.stack.enable = true;
          # };

          # FHS could be used as a fallback option when process-compose fails to see dependencies.
          # In principle it's better to be avoided, all dependencies should be properly propageted in the dev shell.
          packages.fhsShell = pkgs.buildFHSEnv {
            name = "bonx-dev-fhs";
            targetPkgs = pkgs: with pkgs; [
            ];
            runScript = "zsh";
            profile = ''
              export CGO_ENABLED=1
              export ROOT=$PWD
              export ENVIRONMENT=development
            '';
          };

        };
    };
}
