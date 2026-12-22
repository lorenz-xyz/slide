{
  description = "Development environment for the Go driving game and React UI";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { nixpkgs, ... }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
    in {
      devShells = forAllSystems (system:
        let
          pkgs = import nixpkgs {
            inherit system;
            config.permittedInsecurePackages = [ "cypress-16.2.1" ];
          };
        in {
          default = pkgs.mkShell {
            packages = with pkgs; [
              go
              nodejs_22
              gnumake
              golangci-lint
              chromium
              cypress
              git
            ];
            CHROME_BIN = "${pkgs.chromium}/bin/chromium";
            CYPRESS_INSTALL_BINARY = "0";
            CYPRESS_RUN_BINARY = "${pkgs.cypress}/bin/Cypress";
          };
        });
    };
}
