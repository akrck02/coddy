package jvm

import "testing"

func TestAJarLocationNamesItsClass(test *testing.T) {
	uri := "jdt://contents/lamp-1.0-SNAPSHOT.jar/org.lighthouse.lamp/Lamp.java?=keeper/%5C/home%5C/.m2%5C/lamp.jar=/%3Corg.lighthouse.lamp%28Lamp.class"
	kotlin := "jar:///home/.gradle/caches/lamp-1.0.jar!/org/lighthouse/lamp/Lamp$Beam.class"
	for _, each := range []string{uri, kotlin} {
		if packageName, class, found := classInJar(each); !found || packageName != "org.lighthouse.lamp" || class != "Lamp" {
			test.Errorf("the class of %s is %q %q (%t)", each, packageName, class, found)
		}
	}
	if _, _, found := classInJar("file:///lamp/Lamp.java"); found {
		test.Error("a file is taken for a class in a jar")
	}
}
