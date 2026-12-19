{
  description = "a little music application made in rust";
  inputs = {
    nixpkgs.url = "nixpkgs/nixos-unstable";
  };
  outputs = inputs@{ self, nixpkgs, ... }: let
    system = "x86_64-linux";
    pkgs = nixpkgs.legacyPackages.${system};
  in {
    devShells.${system}.default = pkgs.mkShell {
      packages = [
        pkgs.go
        pkgs.gopls
      ];
    };
  };
}
