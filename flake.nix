{
  inputs = {
    nixpkgs.url = "github:cachix/devenv-nixpkgs/rolling";
    systems.url = "github:nix-systems/default";
    devenv.url = "github:cachix/devenv";
    devenv.inputs.nixpkgs.follows = "nixpkgs";
  };

  nixConfig = {
    extra-trusted-public-keys = "devenv.cachix.org-1:w1cLUi8dv3hnoSPGAuibQv+f9TZLr6cv/Hm9XgU50cw=";
    extra-substituters = "https://devenv.cachix.org";
  };

  outputs = { self, nixpkgs, devenv, systems, ... } @ inputs:
    let
      forEachSystem = nixpkgs.lib.genAttrs (import systems);
    in
    {
      packages = forEachSystem (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in {
          default = pkgs.buildGoModule {
            pname = "brain-ingest";
            version = "0.1.0";
            src = ./.; # Assumes main.go and go.mod are in this folder

            # No third-party dependencies
            vendorHash = null;

            # Since it's a simple one-file tool, we don't need much else
            subPackages = [ "." ];
          };
        }
      );
      devShells = forEachSystem
        (system:
          let
            pkgs = nixpkgs.legacyPackages.${system};
          in
          {
            default = devenv.lib.mkShell {
              inherit inputs pkgs;
              modules = [
                {
                  # 1. Provide Go only in this shell
                  languages.go.enable = true;

                  # 2. Helpful aliases for testing
                  enterShell = ''
                    echo "🧠 Brain Ingest Dev Shell"
                    echo "Run 'go build -o brain-ingest' to create the binary."
                  '';

                  # 3. Optional process for testing
                  processes.ingest-test.exec = "go run main.go";
                }
              ];
            };
          });
    };
}
